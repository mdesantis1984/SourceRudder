package connectors

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mdesantis1984/SourceRudder/pkg/types"
)

// DefaultExaEndpoint is the keyless hosted Exa MCP endpoint.
const DefaultExaEndpoint = "https://mcp.exa.ai/mcp"

// exaRateLimitedFlag is how the hosted Exa MCP reports a rate limit: inside
// an HTTP 200 response, never as a 429 (verified live, S5).
const exaRateLimitedFlag = "ai.exa/rateLimited"

// ExaProvider is the keyless hosted Exa MCP web search (tools/call
// web_search_exa over JSON-RPC). No API key is ever sent; queries leave the
// LAN to mcp.exa.ai when it is enabled.
type ExaProvider struct {
	endpoint   string
	httpClient *http.Client
}

// NewExaProvider returns an Exa provider. An empty endpoint selects the
// public production endpoint; tests pass an httptest server URL.
func NewExaProvider(endpoint string) *ExaProvider {
	if endpoint == "" {
		endpoint = DefaultExaEndpoint
	}
	return &ExaProvider{
		endpoint:   endpoint,
		httpClient: &http.Client{Timeout: DefaultWebProviderTimeout},
	}
}

func (p *ExaProvider) Name() string { return "exa" }

func (p *ExaProvider) Search(ctx context.Context, query string, maxResults int) ([]types.SearchResultItem, error) {
	body, err := json.Marshal(map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]interface{}{
			"name": "web_search_exa",
			"arguments": map[string]interface{}{
				"query":      query,
				"numResults": maxResults,
			},
		},
	})
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json, text/event-stream")

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("exa request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, &RateLimitError{Provider: p.Name(), RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"))}
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("exa error: HTTP %d", resp.StatusCode)
	}

	payload, err := p.extractRPCPayload(resp)
	if err != nil {
		return nil, err
	}
	return p.parseRPCPayload(payload)
}

// extractRPCPayload returns the JSON-RPC response object: either the raw JSON
// body or the data: line of the SSE stream the hosted MCP answers with.
func (p *ExaProvider) extractRPCPayload(resp *http.Response) ([]byte, error) {
	contentType := resp.Header.Get("Content-Type")
	if !strings.Contains(contentType, "text/event-stream") {
		var buf bytes.Buffer
		if _, err := buf.ReadFrom(resp.Body); err != nil {
			return nil, fmt.Errorf("exa read error: %w", err)
		}
		return buf.Bytes(), nil
	}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	var last []byte
	for scanner.Scan() {
		line := scanner.Text()
		if data, ok := strings.CutPrefix(line, "data:"); ok {
			trimmed := strings.TrimSpace(data)
			if trimmed != "" {
				last = []byte(trimmed)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("exa stream error: %w", err)
	}
	if last == nil {
		return nil, fmt.Errorf("exa: event stream carried no data payload")
	}
	return last, nil
}

func (p *ExaProvider) parseRPCPayload(payload []byte) ([]types.SearchResultItem, error) {
	var rpc struct {
		Result *struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
			IsError bool                   `json:"isError"`
			Meta    map[string]interface{} `json:"_meta"`
		} `json:"result"`
		Error *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
		Meta map[string]interface{} `json:"_meta"`
	}
	if err := json.Unmarshal(payload, &rpc); err != nil {
		return nil, fmt.Errorf("exa decode error: %w", err)
	}
	if flagTrue(rpc.Meta, exaRateLimitedFlag) || (rpc.Result != nil && flagTrue(rpc.Result.Meta, exaRateLimitedFlag)) {
		return nil, &RateLimitError{Provider: p.Name()}
	}
	if rpc.Error != nil {
		return nil, fmt.Errorf("exa error: %s", rpc.Error.Message)
	}
	if rpc.Result == nil {
		return nil, fmt.Errorf("exa: response carried no result")
	}
	if rpc.Result.IsError {
		text := ""
		if len(rpc.Result.Content) > 0 {
			text = rpc.Result.Content[0].Text
		}
		return nil, fmt.Errorf("exa tool error: %s", text)
	}
	var items []types.SearchResultItem
	for _, block := range rpc.Result.Content {
		if block.Type != "" && block.Type != "text" {
			continue
		}
		items = append(items, parseExaText(block.Text, p.Name())...)
	}
	return items, nil
}

func flagTrue(meta map[string]interface{}, key string) bool {
	if meta == nil {
		return false
	}
	v, ok := meta[key].(bool)
	return ok && v
}

// parseExaText parses the plain-text result blocks the hosted Exa MCP
// returns: "Title: ...\nURL: ...\nPublished: ...\nAuthor: ...\nHighlights:"
// followed by highlight lines, one block per result.
func parseExaText(text, source string) []types.SearchResultItem {
	var items []types.SearchResultItem
	var current *types.SearchResultItem
	var highlights []string
	inHighlights := false

	flush := func() {
		if current == nil {
			return
		}
		current.Snippet = strings.Join(highlights, " ")
		if current.URL != "" {
			current.CitationID = webCitationID(current.URL)
			items = append(items, *current)
		}
		current = nil
		highlights = nil
		inHighlights = false
	}

	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		switch {
		case strings.HasPrefix(line, "Title: "):
			flush()
			current = &types.SearchResultItem{
				Title:  strings.TrimPrefix(line, "Title: "),
				Source: source,
				Type:   "web",
			}
		case current == nil:
			// Preamble before the first block.
		case strings.HasPrefix(line, "URL: "):
			current.URL = strings.TrimPrefix(line, "URL: ")
			inHighlights = false
		case strings.HasPrefix(line, "Published: "):
			if ts := parseExaTime(strings.TrimPrefix(line, "Published: ")); ts != nil {
				current.PublishedAt = ts
			}
			inHighlights = false
		case strings.HasPrefix(line, "Author: "):
			current.Author = strings.TrimPrefix(line, "Author: ")
			inHighlights = false
		case line == "Highlights:":
			inHighlights = true
		case inHighlights && line != "":
			highlights = append(highlights, strings.TrimPrefix(line, "- "))
		}
	}
	flush()
	return items
}

func parseExaTime(value string) *time.Time {
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02"} {
		if ts, err := time.Parse(layout, value); err == nil {
			return &ts
		}
	}
	return nil
}
