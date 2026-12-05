package connectors

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mdesantis1984/SourceRudder/internal/cache"
	"github.com/mdesantis1984/SourceRudder/pkg/types"
)

// TestFanoutResponseWithFailedProviderIsNotCached (S6): a merged response in
// which any enabled provider failed or was skipped is degraded; it must not
// be cached, so the provider's results reappear as soon as it recovers
// instead of a providerless answer being served for the full cache TTL.
func TestFanoutResponseWithFailedProviderIsNotCached(t *testing.T) {
	sx := newPagedSearxng(t, map[string][]string{"1": {"https://a.example/1"}})
	bad := &stubWebProvider{name: "keenable", err: errors.New("boom")}
	c := NewFanoutWebConnector(NewWebConnector(sx.URL, cache.NewService(300)), true, bad)
	req := &types.SearchRequest{Query: "degraded cache", MaxResults: 5}

	first, err := c.Search(context.Background(), req)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if first.Cached || !warningsContain(first.Warnings, "keenable") {
		t.Fatalf("first answer: cached=%v warnings=%v, want a fresh degraded answer", first.Cached, first.Warnings)
	}

	// The provider is cooling down: the repeat is degraded too (skip) and
	// must also not come from, nor land in, the cache.
	second, err := c.Search(context.Background(), req)
	if err != nil {
		t.Fatalf("second Search() error = %v", err)
	}
	if second.Cached {
		t.Fatal("a response with a failed provider was served from cache")
	}
	if !warningsContain(second.Warnings, "keenable") {
		t.Fatalf("second Warnings = %v, want a keenable cool-down warning", second.Warnings)
	}

	// The provider recovers: the same query must reach it, not a stale
	// cached answer that is missing its results.
	c.providers[0].startCooldown(time.Time{})
	bad.err = nil
	bad.items = []types.SearchResultItem{stubItem("keenable", "https://c.example/3")}
	third, err := c.Search(context.Background(), req)
	if err != nil {
		t.Fatalf("third Search() error = %v", err)
	}
	if third.Cached {
		t.Fatal("recovered provider: answer still served from the degraded cache entry")
	}
	if want := []string{"searxng", "keenable"}; !reflect.DeepEqual(third.SourcesUsed, want) {
		t.Fatalf("SourcesUsed = %v, want %v", third.SourcesUsed, want)
	}
	if len(third.Results) != 2 {
		t.Fatalf("Results = %+v, want searxng + keenable", third.Results)
	}

	// Healthy answers keep being cached.
	fourth, err := c.Search(context.Background(), req)
	if err != nil {
		t.Fatalf("fourth Search() error = %v", err)
	}
	if !fourth.Cached {
		t.Fatal("healthy fan-out answer must be cached")
	}
}

// TestFanoutWarningNamesProviderOnce: provider errors that already name the
// provider (like RateLimitError) must not be prefixed with it again.
func TestFanoutWarningNamesProviderOnce(t *testing.T) {
	sx := newPagedSearxng(t, map[string][]string{"1": {"https://a.example/1"}})
	limited := &stubWebProvider{name: "keenable", err: &RateLimitError{Provider: "keenable", RetryAfter: 2 * time.Minute}}
	c := NewFanoutWebConnector(NewWebConnector(sx.URL, cache.NewService(300)), true, limited)

	resp, err := c.Search(context.Background(), &types.SearchRequest{Query: "prefix once", MaxResults: 5})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	found := false
	for _, w := range resp.Warnings {
		if strings.Contains(w, "keenable: keenable:") {
			t.Errorf("warning repeats the provider prefix: %q", w)
		}
		if strings.HasPrefix(w, "keenable: rate limited") {
			found = true
		}
	}
	if !found {
		t.Errorf("Warnings = %v, want one starting with %q", resp.Warnings, "keenable: rate limited")
	}
}

// TestBuildWebProvidersDedupesNames: a duplicated name must not make
// search_web query that provider twice.
func TestBuildWebProvidersDedupesNames(t *testing.T) {
	searxng, providers, unknown := BuildWebProviders("keenable,keenable,searxng,searxng")
	if !searxng || len(unknown) != 0 {
		t.Fatalf("searxng=%v unknown=%v", searxng, unknown)
	}
	if len(providers) != 1 || providers[0].Name() != "keenable" {
		t.Fatalf("providers = %d, want keenable exactly once", len(providers))
	}

	_, _, unknown = BuildWebProviders("bogus,bogus")
	if len(unknown) != 1 || unknown[0] != "bogus" {
		t.Errorf("unknown = %v, want [bogus]", unknown)
	}
}

// TestFanoutSlowPlusStalledSSEProviderDoesNotDelayCall (S4): one provider
// that answers too slowly plus a real Exa SSE stream that stalls forever must
// both be cut off at their own timeout, never delaying the merged answer.
func TestFanoutSlowPlusStalledSSEProviderDoesNotDelayCall(t *testing.T) {
	sx := newPagedSearxng(t, map[string][]string{"1": {"https://a.example/1"}})

	stall := make(chan struct{})
	sse := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		if f, ok := w.(http.Flusher); ok {
			fmt.Fprint(w, "data: ")
			f.Flush()
		}
		select {
		case <-stall:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(func() { close(stall); sse.Close() })

	slow := &stubWebProvider{name: "keenable", delay: 2 * time.Second, items: []types.SearchResultItem{stubItem("keenable", "https://c.example/3")}}
	c := NewFanoutWebConnector(NewWebConnector(sx.URL, cache.NewService(300)), true, slow, NewExaProvider(sse.URL))
	c.SetProviderTimeout("keenable", 100*time.Millisecond)
	c.SetProviderTimeout("exa", 100*time.Millisecond)

	start := time.Now()
	resp, err := c.Search(context.Background(), &types.SearchRequest{Query: "stalled sse", MaxResults: 5})
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if elapsed > time.Second {
		t.Errorf("fan-out took %v; a stalled provider must not delay the call past its own timeout", elapsed)
	}
	if len(resp.Results) != 1 || resp.Results[0].Source != "searxng" {
		t.Fatalf("Results = %+v, want only the SearXNG result", resp.Results)
	}
	if !warningsContain(resp.Warnings, "keenable") || !warningsContain(resp.Warnings, "exa") {
		t.Errorf("Warnings = %v, want keenable and exa timeout warnings", resp.Warnings)
	}
}

// TestFanoutKeenable429RetryAfterGivesTwoMinuteCooldown (S6): a real HTTP 429
// with Retry-After: 120 cools Keenable down for 2 minutes; across two fan-out
// calls the provider endpoint is hit exactly once.
func TestFanoutKeenable429RetryAfterGivesTwoMinuteCooldown(t *testing.T) {
	sx := newPagedSearxng(t, map[string][]string{"1": {"https://a.example/1"}})
	var hits atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Retry-After", "120")
		http.Error(w, "slow down", http.StatusTooManyRequests)
	}))
	t.Cleanup(upstream.Close)

	c := NewFanoutWebConnector(NewWebConnector(sx.URL, cache.NewService(300)), true, NewKeenableProvider(upstream.URL))

	resp, err := c.Search(context.Background(), &types.SearchRequest{Query: "rl first", MaxResults: 5})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if !warningsContain(resp.Warnings, "2m0s") {
		t.Errorf("Warnings = %v, want the 2 minute cool-down from Retry-After: 120", resp.Warnings)
	}

	if _, err := c.Search(context.Background(), &types.SearchRequest{Query: "rl second", MaxResults: 5}); err != nil {
		t.Fatalf("second Search() error = %v", err)
	}
	if got := hits.Load(); got != 1 {
		t.Errorf("keenable endpoint hits = %d, want 1 across two calls", got)
	}
	until := c.providers[0].coolUntil
	if remaining := time.Until(until); remaining < 90*time.Second || remaining > 2*time.Minute {
		t.Errorf("cool-down remaining = %v, want about 2 minutes", remaining)
	}
}
