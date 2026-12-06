package connectors

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/mdesantis1984/SourceRudder/pkg/types"
)

// DefaultKeenableEndpoint is the keyless Keenable public search endpoint.
const DefaultKeenableEndpoint = "https://api.keenable.ai/v1/search/public"

// keenableTitle identifies this client to Keenable, as its public API asks.
const keenableTitle = "SourceRudder"

// KeenableProvider is the keyless Keenable hosted web search. No API key is
// ever sent; queries leave the LAN to api.keenable.ai when it is enabled.
type KeenableProvider struct {
	endpoint   string
	httpClient *http.Client
}

// NewKeenableProvider returns a Keenable provider. An empty endpoint selects
// the public production endpoint; tests pass an httptest server URL.
func NewKeenableProvider(endpoint string) *KeenableProvider {
	if endpoint == "" {
		endpoint = DefaultKeenableEndpoint
	}
	return &KeenableProvider{
		endpoint: endpoint,
		// The per-call context applied by the fan-out carries the real
		// timeout; this client bound is only a safety net.
		httpClient: &http.Client{Timeout: DefaultWebProviderTimeout},
	}
}

func (p *KeenableProvider) Name() string { return "keenable" }

func (p *KeenableProvider) Search(ctx context.Context, query string, maxResults int) ([]types.SearchResultItem, error) {
	body, err := json.Marshal(map[string]interface{}{
		"query":       query,
		"max_results": maxResults,
	})
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("X-Keenable-Title", keenableTitle)

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("keenable request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, &RateLimitError{Provider: p.Name(), RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"))}
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("keenable error: HTTP %d", resp.StatusCode)
	}

	var decoded struct {
		Results []struct {
			Title       string `json:"title"`
			URL         string `json:"url"`
			Description string `json:"description"`
			Snippet     string `json:"snippet"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("keenable decode error: %w", err)
	}

	items := make([]types.SearchResultItem, 0, len(decoded.Results))
	for _, r := range decoded.Results {
		if r.URL == "" {
			continue
		}
		snippet := r.Snippet
		if snippet == "" {
			snippet = r.Description
		}
		items = append(items, types.SearchResultItem{
			Title:      r.Title,
			URL:        r.URL,
			Snippet:    snippet,
			Source:     p.Name(),
			Type:       "web",
			CitationID: webCitationID(r.URL),
		})
	}
	return items, nil
}
