package connectors

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/mdesantis1984/SourceRudder/internal/cache"
	"github.com/mdesantis1984/SourceRudder/internal/normalization"
	"github.com/mdesantis1984/SourceRudder/pkg/types"
)

// FanoutWebConnector serves search_web: it queries SearXNG and every enabled
// keyless hosted provider concurrently and merges the answers. It is a
// fan-out, not a fallback chain: one provider failing, timing out or being
// rate limited never fails the call and never delays it past that provider's
// own timeout (S4). It embeds the plain WebConnector so the SearXNG cache,
// extras and lazy NextPage paging keep working unchanged; official_docs keeps
// using the plain connector directly, so only search_web fans out.
type FanoutWebConnector struct {
	*WebConnector
	searxngEnabled bool
	providers      []*webProviderState
	cooldown       time.Duration
}

// webProviderState wraps one provider with its own timeout and in-memory
// cool-down (S6).
type webProviderState struct {
	provider WebProvider
	timeout  time.Duration

	mu        sync.Mutex
	coolUntil time.Time
}

func (st *webProviderState) coolingDown(now time.Time) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	return now.Before(st.coolUntil)
}

func (st *webProviderState) startCooldown(until time.Time) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.coolUntil = until
}

// NewFanoutWebConnector wraps the plain web connector with the enabled
// hosted providers. With searxngEnabled and no providers it behaves exactly
// like the plain connector.
func NewFanoutWebConnector(web *WebConnector, searxngEnabled bool, providers ...WebProvider) *FanoutWebConnector {
	states := make([]*webProviderState, 0, len(providers))
	for _, p := range providers {
		states = append(states, &webProviderState{provider: p, timeout: DefaultWebProviderTimeout})
	}
	return &FanoutWebConnector{
		WebConnector:   web,
		searxngEnabled: searxngEnabled,
		providers:      states,
		cooldown:       DefaultWebProviderCooldown,
	}
}

// SetProviderTimeout overrides one provider's own timeout (default 6 s).
func (c *FanoutWebConnector) SetProviderTimeout(name string, timeout time.Duration) {
	if timeout <= 0 {
		return
	}
	for _, st := range c.providers {
		if st.provider.Name() == name {
			st.timeout = timeout
		}
	}
}

// sourceSet is the enabled provider names, in configuration order; it feeds
// the cache key so toggling the provider list never serves a stale mix.
func (c *FanoutWebConnector) sourceSet() []string {
	set := make([]string, 0, len(c.providers)+1)
	if c.searxngEnabled {
		set = append(set, "searxng")
	}
	for _, st := range c.providers {
		set = append(set, st.provider.Name())
	}
	return set
}

func (c *FanoutWebConnector) Search(ctx context.Context, req *types.SearchRequest) (*types.SearchResponse, error) {
	// SearXNG-only configuration: exactly the pre-fan-out behavior,
	// including the cache key.
	if len(c.providers) == 0 && c.searxngEnabled {
		return c.WebConnector.Search(ctx, req)
	}

	query := strings.TrimSpace(req.Query)
	maxResults := getMaxResults(req.MaxResults, defaultWebMaxResults)
	cacheKey := cache.GenerateSearchCacheKey(query, c.sourceSet(), req, maxResults)
	if cached, ok, _ := c.cacheSvc.Get(ctx, cacheKey); ok {
		log.Printf("[web] fan-out cache hit for query: %s", query)
		cachedResp := &types.SearchResponse{}
		if err := json.Unmarshal(cached.Payload, cachedResp); err == nil {
			cachedResp.Cached = true
			return cachedResp, nil
		}
	}

	type providerOutcome struct {
		items   []types.SearchResultItem
		warning string
		ok      bool
	}
	now := time.Now()
	outcomes := make([]providerOutcome, len(c.providers))
	var wg sync.WaitGroup
	for i, st := range c.providers {
		name := st.provider.Name()
		if st.coolingDown(now) {
			outcomes[i] = providerOutcome{warning: name + ": cooling down, skipped"}
			continue
		}
		wg.Add(1)
		go func(i int, st *webProviderState) {
			defer wg.Done()
			pctx, cancel := context.WithTimeout(ctx, st.timeout)
			defer cancel()
			items, err := st.provider.Search(pctx, query, maxResults)
			if err != nil {
				d := c.cooldown
				var rl *RateLimitError
				if errors.As(err, &rl) && rl.RetryAfter > 0 {
					d = rl.RetryAfter
				}
				st.startCooldown(time.Now().Add(d))
				// Errors like RateLimitError already name the provider; never
				// repeat the prefix in the warning.
				msg := strings.TrimPrefix(err.Error(), name+": ")
				outcomes[i] = providerOutcome{warning: fmt.Sprintf("%s: %s (cooling down for %s)", name, msg, d)}
				return
			}
			outcomes[i] = providerOutcome{items: items, ok: true}
		}(i, st)
	}

	base := c.searxngBase(ctx, req)
	wg.Wait()

	lists := make([][]types.SearchResultItem, 0, len(c.providers)+1)
	lists = append(lists, base.Results)
	sourcesUsed := make([]string, 0, len(c.providers)+1)
	if c.searxngEnabled {
		sourcesUsed = append(sourcesUsed, "searxng")
	}
	warnings := base.Warnings
	degraded := base.Partial
	for i, st := range c.providers {
		out := outcomes[i]
		if out.warning != "" {
			warnings = append(warnings, out.warning)
		}
		if out.ok {
			lists = append(lists, out.items)
			sourcesUsed = append(sourcesUsed, st.provider.Name())
		} else {
			degraded = true
		}
	}

	resp := base
	resp.Results = interleaveWebResults(maxResults, lists...)
	resp.SourcesUsed = sourcesUsed
	resp.Warnings = warnings
	resp.Cached = false

	// A merged answer in which any enabled provider failed or was skipped is
	// degraded (S6): it is never cached, so the provider's results come back
	// the moment it recovers instead of a providerless answer being served for
	// the full TTL. The SearXNG leg keeps its own cache inside the embedded
	// connector, so repeats stay cheap. The plain SearXNG `partial` semantics
	// are untouched.
	if !degraded {
		cacheSearxngResponse(ctx, c.cacheSvc, cacheKey, resp)
	}
	return resp, nil
}

// searxngBase runs the SearXNG leg through the embedded connector (cache,
// extras, pages and degradation warnings unchanged) or returns an empty base
// when the operator removed searxng from the provider list.
func (c *FanoutWebConnector) searxngBase(ctx context.Context, req *types.SearchRequest) *types.SearchResponse {
	if !c.searxngEnabled {
		return &types.SearchResponse{
			Query:    req.Query,
			Results:  []types.SearchResultItem{},
			Strategy: "web_providers",
		}
	}
	resp, err := c.WebConnector.Search(ctx, req)
	if err != nil || resp == nil {
		out := &types.SearchResponse{
			Query:    req.Query,
			Results:  []types.SearchResultItem{},
			Strategy: "searxng",
			Partial:  true,
		}
		if err != nil {
			out.Warnings = append(out.Warnings, "searxng: "+err.Error())
		}
		return out
	}
	return resp
}

// interleaveWebResults merges the per-provider lists round-robin so no single
// provider fills the top, dedupes by canonical URL keeping the first
// occurrence, and re-scores the merged order descending (S8). The full unique
// list is returned; the MCP result-set store pages it with maxResults.
func interleaveWebResults(maxResults int, lists ...[]types.SearchResultItem) []types.SearchResultItem {
	total := 0
	for _, l := range lists {
		total += len(l)
	}
	seen := make(map[string]struct{}, total)
	merged := make([]types.SearchResultItem, 0, total)
	for round := 0; ; round++ {
		progressed := false
		for _, l := range lists {
			if round >= len(l) {
				continue
			}
			progressed = true
			item := l[round]
			key := normalization.ExtractCanonicalURL(item.URL)
			if key == "" {
				key = item.URL
			}
			if key != "" {
				if _, dup := seen[key]; dup {
					continue
				}
				seen[key] = struct{}{}
			}
			merged = append(merged, item)
		}
		if !progressed {
			break
		}
	}
	for i := range merged {
		merged[i].Score = float64(maxResults - i)
	}
	return merged
}

// BuildWebProviders parses the -web-providers / WEB_PROVIDERS list (S7).
// It reports whether searxng is enabled, builds the hosted providers in list
// order, and returns any unknown names so the operator sees the typo. A
// duplicated name enables its provider once. No API key is read for any
// provider.
func BuildWebProviders(list string) (searxngEnabled bool, providers []WebProvider, unknown []string) {
	seen := make(map[string]struct{})
	for _, raw := range strings.Split(list, ",") {
		name := strings.ToLower(strings.TrimSpace(raw))
		if name == "" {
			continue
		}
		if _, dup := seen[name]; dup {
			continue
		}
		seen[name] = struct{}{}
		switch name {
		case "searxng":
			searxngEnabled = true
		case "keenable":
			providers = append(providers, NewKeenableProvider(""))
		case "exa":
			providers = append(providers, NewExaProvider(""))
		default:
			unknown = append(unknown, name)
		}
	}
	return searxngEnabled, providers, unknown
}
