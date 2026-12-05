package connectors

import (
	"context"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mdesantis1984/SourceRudder/internal/cache"
	"github.com/mdesantis1984/SourceRudder/pkg/types"
)

// stubWebProvider is an in-memory WebProvider; tests never reach a real
// hosted service.
type stubWebProvider struct {
	name  string
	items []types.SearchResultItem
	err   error
	delay time.Duration
	calls int32
}

func (s *stubWebProvider) Name() string { return s.name }

func (s *stubWebProvider) Search(ctx context.Context, query string, maxResults int) ([]types.SearchResultItem, error) {
	atomic.AddInt32(&s.calls, 1)
	if s.delay > 0 {
		select {
		case <-time.After(s.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if s.err != nil {
		return nil, s.err
	}
	return append([]types.SearchResultItem(nil), s.items...), nil
}

func stubItem(name, url string) types.SearchResultItem {
	return types.SearchResultItem{Title: "from " + name, URL: url, Snippet: "s", Source: name, Type: "web"}
}

// TestFanoutMergesAndDedupes: search_web queries SearXNG and every enabled
// provider and merges: interleaved so no single provider fills the top,
// deduped by canonical URL, per-item provider attribution kept (S4, S8).
func TestFanoutMergesAndDedupes(t *testing.T) {
	sx := newPagedSearxng(t, map[string][]string{
		"1": {"https://a.example/1", "https://b.example/2"},
	})
	keen := &stubWebProvider{name: "keenable", items: []types.SearchResultItem{
		stubItem("keenable", "https://b.example/2"), // duplicate of SearXNG's second result
		stubItem("keenable", "https://c.example/3"),
	}}
	exa := &stubWebProvider{name: "exa", items: []types.SearchResultItem{
		stubItem("exa", "https://d.example/4"),
	}}
	c := NewFanoutWebConnector(NewWebConnector(sx.URL, cache.NewService(300)), true, keen, exa)

	resp, err := c.Search(context.Background(), &types.SearchRequest{Query: "merge me", MaxResults: 10})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if resp.Strategy != "searxng" {
		t.Errorf("Strategy = %q, want searxng", resp.Strategy)
	}
	urls := make([]string, 0, len(resp.Results))
	for _, r := range resp.Results {
		urls = append(urls, r.URL)
	}
	// Round-robin: searxng[0], keenable[0], exa[0], then searxng[1] is a
	// duplicate of keenable[0] and is dropped, then keenable[1].
	want := []string{"https://a.example/1", "https://b.example/2", "https://d.example/4", "https://c.example/3"}
	if !reflect.DeepEqual(urls, want) {
		t.Fatalf("merged URLs = %v, want %v", urls, want)
	}
	if resp.Results[1].Source != "keenable" {
		t.Errorf("dedupe must keep the first occurrence; Results[1].Source = %q", resp.Results[1].Source)
	}
	if resp.Results[0].Source != "searxng" {
		t.Errorf("Results[0].Source = %q, want searxng", resp.Results[0].Source)
	}
	for i := 1; i < len(resp.Results); i++ {
		if resp.Results[i].Score >= resp.Results[i-1].Score {
			t.Errorf("scores must strictly decrease in merged order: %v >= %v", resp.Results[i].Score, resp.Results[i-1].Score)
		}
	}
	if want := []string{"searxng", "keenable", "exa"}; !reflect.DeepEqual(resp.SourcesUsed, want) {
		t.Errorf("SourcesUsed = %v, want %v", resp.SourcesUsed, want)
	}
	if atomic.LoadInt32(&keen.calls) != 1 || atomic.LoadInt32(&exa.calls) != 1 {
		t.Errorf("provider calls = %d/%d, want 1/1", keen.calls, exa.calls)
	}
}

// TestFanoutFailingProviderDoesNotFailCallAndCoolsDown (S4, S6): a failing
// provider never fails the call; it is reported in warnings and skipped for
// the cool-down on the next search.
func TestFanoutFailingProviderDoesNotFailCallAndCoolsDown(t *testing.T) {
	sx := newPagedSearxng(t, map[string][]string{"1": {"https://a.example/1"}})
	bad := &stubWebProvider{name: "keenable", err: errors.New("boom")}
	c := NewFanoutWebConnector(NewWebConnector(sx.URL, cache.NewService(300)), true, bad)

	resp, err := c.Search(context.Background(), &types.SearchRequest{Query: "first", MaxResults: 5})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(resp.Results) != 1 || resp.Results[0].URL != "https://a.example/1" {
		t.Fatalf("Results = %+v, want the SearXNG result", resp.Results)
	}
	if !warningsContain(resp.Warnings, "keenable") {
		t.Errorf("Warnings = %v, want a keenable failure warning", resp.Warnings)
	}
	if want := []string{"searxng"}; !reflect.DeepEqual(resp.SourcesUsed, want) {
		t.Errorf("SourcesUsed = %v, want %v", resp.SourcesUsed, want)
	}

	resp2, err := c.Search(context.Background(), &types.SearchRequest{Query: "second", MaxResults: 5})
	if err != nil {
		t.Fatalf("second Search() error = %v", err)
	}
	if got := atomic.LoadInt32(&bad.calls); got != 1 {
		t.Errorf("provider calls = %d, want 1 (cooling down after the failure)", got)
	}
	if !warningsContain(resp2.Warnings, "keenable") {
		t.Errorf("second Warnings = %v, want a keenable cool-down warning", resp2.Warnings)
	}
}

// TestFanoutSlowProviderDoesNotDelayCall (S4): a provider that exceeds its
// own timeout is cut off at that timeout, never delaying the merged answer,
// and enters cool-down.
func TestFanoutSlowProviderDoesNotDelayCall(t *testing.T) {
	sx := newPagedSearxng(t, map[string][]string{"1": {"https://a.example/1"}})
	slow := &stubWebProvider{name: "exa", delay: 2 * time.Second, items: []types.SearchResultItem{stubItem("exa", "https://d.example/4")}}
	c := NewFanoutWebConnector(NewWebConnector(sx.URL, cache.NewService(300)), true, slow)
	c.SetProviderTimeout("exa", 50*time.Millisecond)

	start := time.Now()
	resp, err := c.Search(context.Background(), &types.SearchRequest{Query: "slow", MaxResults: 5})
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if elapsed > time.Second {
		t.Errorf("fan-out took %v; the slow provider must not delay the call past its own timeout", elapsed)
	}
	if len(resp.Results) != 1 || resp.Results[0].Source != "searxng" {
		t.Fatalf("Results = %+v, want only the SearXNG result", resp.Results)
	}
	if !warningsContain(resp.Warnings, "exa") {
		t.Errorf("Warnings = %v, want an exa timeout warning", resp.Warnings)
	}

	if _, err := c.Search(context.Background(), &types.SearchRequest{Query: "slow again", MaxResults: 5}); err != nil {
		t.Fatalf("second Search() error = %v", err)
	}
	if got := atomic.LoadInt32(&slow.calls); got != 1 {
		t.Errorf("provider calls = %d, want 1 (cooling down after the timeout)", got)
	}
}

// TestFanoutRateLimitedProviderEntersCooldown (S5, S6): a rate-limited
// provider is skipped for the upstream-provided Retry-After and reported in
// warnings; the others keep answering.
func TestFanoutRateLimitedProviderEntersCooldown(t *testing.T) {
	sx := newPagedSearxng(t, map[string][]string{"1": {"https://a.example/1"}})
	limited := &stubWebProvider{name: "exa", err: &RateLimitError{Provider: "exa", RetryAfter: time.Hour}}
	keen := &stubWebProvider{name: "keenable", items: []types.SearchResultItem{stubItem("keenable", "https://c.example/3")}}
	c := NewFanoutWebConnector(NewWebConnector(sx.URL, cache.NewService(300)), true, keen, limited)

	resp, err := c.Search(context.Background(), &types.SearchRequest{Query: "rl one", MaxResults: 5})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if !warningsContain(resp.Warnings, "rate limited") {
		t.Errorf("Warnings = %v, want a rate-limit warning", resp.Warnings)
	}
	if want := []string{"searxng", "keenable"}; !reflect.DeepEqual(resp.SourcesUsed, want) {
		t.Errorf("SourcesUsed = %v, want %v", resp.SourcesUsed, want)
	}

	if _, err := c.Search(context.Background(), &types.SearchRequest{Query: "rl two", MaxResults: 5}); err != nil {
		t.Fatalf("second Search() error = %v", err)
	}
	if got := atomic.LoadInt32(&limited.calls); got != 1 {
		t.Errorf("rate-limited provider calls = %d, want 1", got)
	}
	if got := atomic.LoadInt32(&keen.calls); got != 2 {
		t.Errorf("healthy provider calls = %d, want 2", got)
	}
}

// TestFanoutSearxngOnlyIsExactlyTheOldBehavior (S3): with only SearXNG
// enabled, search_web's connector answer is byte-for-byte what the plain
// WebConnector returned before the fan-out existed.
func TestFanoutSearxngOnlyIsExactlyTheOldBehavior(t *testing.T) {
	sx := newPagedSearxng(t, map[string][]string{
		"1": {"https://a.example/1", "https://b.example/2"},
		"2": {"https://c.example/3"},
	})
	req := &types.SearchRequest{Query: "baseline", MaxResults: 10, Language: "en"}

	plain := NewWebConnector(sx.URL, cache.NewService(300))
	want, err := plain.Search(context.Background(), req)
	if err != nil {
		t.Fatalf("plain Search() error = %v", err)
	}

	fan := NewFanoutWebConnector(NewWebConnector(sx.URL, cache.NewService(300)), true)
	got, err := fan.Search(context.Background(), req)
	if err != nil {
		t.Fatalf("fanout Search() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("searxng-only fan-out differs from the previous behavior:\n got: %+v\nwant: %+v", got, want)
	}
	if fan.Name() != "web" {
		t.Errorf("Name() = %q, want web", fan.Name())
	}
}

// TestFanoutWithoutSearxng (S7): "searxng" itself is removable; the call is
// served by the hosted providers alone and SearXNG is never queried.
func TestFanoutWithoutSearxng(t *testing.T) {
	sx := newPagedSearxng(t, map[string][]string{"1": {"https://a.example/1"}})
	keen := &stubWebProvider{name: "keenable", items: []types.SearchResultItem{stubItem("keenable", "https://c.example/3")}}
	c := NewFanoutWebConnector(NewWebConnector(sx.URL, cache.NewService(300)), false, keen)

	resp, err := c.Search(context.Background(), &types.SearchRequest{Query: "no sx", MaxResults: 5})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	sx.mu.Lock()
	sxCalls := len(sx.pagenos)
	sx.mu.Unlock()
	if sxCalls != 0 {
		t.Errorf("SearXNG received %d requests, want 0 when disabled", sxCalls)
	}
	if len(resp.Results) != 1 || resp.Results[0].Source != "keenable" {
		t.Fatalf("Results = %+v, want only the keenable result", resp.Results)
	}
	if want := []string{"keenable"}; !reflect.DeepEqual(resp.SourcesUsed, want) {
		t.Errorf("SourcesUsed = %v, want %v", resp.SourcesUsed, want)
	}
}

// TestFanoutCachesMergedResponse: the merged answer is cached like every
// other search_web answer; a repeat query is served from cache without
// calling SearXNG or any provider again.
func TestFanoutCachesMergedResponse(t *testing.T) {
	sx := newPagedSearxng(t, map[string][]string{"1": {"https://a.example/1"}})
	keen := &stubWebProvider{name: "keenable", items: []types.SearchResultItem{stubItem("keenable", "https://c.example/3")}}
	c := NewFanoutWebConnector(NewWebConnector(sx.URL, cache.NewService(300)), true, keen)

	req := &types.SearchRequest{Query: "cache me", MaxResults: 5}
	first, err := c.Search(context.Background(), req)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if first.Cached {
		t.Fatal("first answer must not be cached")
	}
	second, err := c.Search(context.Background(), req)
	if err != nil {
		t.Fatalf("second Search() error = %v", err)
	}
	if !second.Cached {
		t.Fatal("second answer must come from cache")
	}
	if got := atomic.LoadInt32(&keen.calls); got != 1 {
		t.Errorf("provider calls = %d, want 1 (second answer from cache)", got)
	}
}

// TestBuildWebProviders (S7): the provider list is operator-configurable,
// case- and space-tolerant, each entry removable, unknown names reported.
func TestBuildWebProviders(t *testing.T) {
	searxng, providers, unknown := BuildWebProviders("searxng,keenable,exa")
	if !searxng || len(providers) != 2 || len(unknown) != 0 {
		t.Fatalf("default list: searxng=%v providers=%d unknown=%v", searxng, len(providers), unknown)
	}
	if providers[0].Name() != "keenable" || providers[1].Name() != "exa" {
		t.Errorf("provider order = %s,%s", providers[0].Name(), providers[1].Name())
	}

	searxng, providers, unknown = BuildWebProviders(" SearXNG , Exa ")
	if !searxng || len(providers) != 1 || providers[0].Name() != "exa" || len(unknown) != 0 {
		t.Errorf("mixed case list: searxng=%v providers=%v unknown=%v", searxng, providers, unknown)
	}

	searxng, providers, unknown = BuildWebProviders("keenable")
	if searxng || len(providers) != 1 || providers[0].Name() != "keenable" {
		t.Errorf("searxng must be removable: searxng=%v providers=%v", searxng, providers)
	}

	_, _, unknown = BuildWebProviders("searxng,parallel")
	if len(unknown) != 1 || unknown[0] != "parallel" {
		t.Errorf("unknown = %v, want [parallel]", unknown)
	}
}
