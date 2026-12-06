package mcp

import (
	"context"
	"testing"

	"github.com/mdesantis1984/SourceRudder/internal/cache"
	"github.com/mdesantis1984/SourceRudder/internal/connectors"
	"github.com/mdesantis1984/SourceRudder/pkg/types"
)

// fixedWebProvider is an in-memory connectors.WebProvider for the fan-out;
// tests never reach a real hosted service.
type fixedWebProvider struct {
	name  string
	items []types.SearchResultItem
}

func (p *fixedWebProvider) Name() string { return p.name }

func (p *fixedWebProvider) Search(ctx context.Context, query string, maxResults int) ([]types.SearchResultItem, error) {
	return append([]types.SearchResultItem(nil), p.items...), nil
}

// TestSearchWebFanoutLazyPagesNeverRepeatAURL (S8): with the fan-out storing
// hosted-provider results next to the SearXNG ones, paging through the stored
// set and into lazily fetched SearXNG pages via the MCP handler never serves
// the same URL twice — even when a later SearXNG page returns a URL a hosted
// provider already contributed.
func TestSearchWebFanoutLazyPagesNeverRepeatAURL(t *testing.T) {
	sx := newLazySearxng(t, thirtyPerPage)
	provider := &fixedWebProvider{name: "keenable", items: []types.SearchResultItem{
		// Page 2 of thirtyPerPage serves r/29..r/58: both URLs collide with
		// results the lazy extension will fetch later.
		{Title: "dup a", URL: "https://example.test/r/35", Snippet: "s", Source: "keenable", Type: "web"},
		{Title: "dup b", URL: "https://example.test/r/40", Snippet: "s", Source: "keenable", Type: "web"},
	}}
	fan := connectors.NewFanoutWebConnector(connectors.NewWebConnector(sx.URL, cache.NewService(300)), true, provider)
	s := newResultSetServer(t, fan)

	page := mustPaged(t, s, "search_web", map[string]interface{}{"query": "fanout lazy dedupe"})
	seen := map[string]bool{}
	calls := 0
	for {
		for _, r := range page.Results {
			if seen[r.URL] {
				t.Fatalf("duplicate URL served across pages: %s", r.URL)
			}
			seen[r.URL] = true
		}
		if page.NextCursor == "" {
			break
		}
		calls++
		if calls > 15 {
			t.Fatalf("paging did not terminate; searxng requests=%v", sx.requests())
		}
		page = mustPaged(t, s, "search_web", map[string]interface{}{"query": "fanout lazy dedupe", "cursor": page.NextCursor})
	}
	if !seen["https://example.test/r/35"] || !seen["https://example.test/r/40"] {
		t.Fatal("the hosted-provider URLs must be part of the stored set")
	}
	if len(seen) < 40 {
		t.Fatalf("walked only %d unique URLs; the lazy SearXNG extension did not run", len(seen))
	}
}
