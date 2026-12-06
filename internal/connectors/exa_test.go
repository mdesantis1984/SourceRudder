package connectors

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const exaSSEBody = "event: message\n" +
	"data: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"content\":[{\"type\":\"text\",\"text\":\"Title: First Result\\nURL: https://one.example/a\\nPublished: 2025-11-30T10:00:00.000Z\\nAuthor: Jane Roe\\nHighlights:\\nFirst highlight line.\\nSecond highlight line.\\n\\nTitle: Second Result\\nURL: https://two.example/b\\nHighlights:\\nOther snippet.\"}],\"isError\":false}}\n" +
	"\n"

// TestExaProviderParsesSSEResults covers the hosted Exa MCP contract: a
// JSON-RPC tools/call to web_search_exa answered as an SSE data: line whose
// result.content[0].text holds Title/URL/Published/Author/Highlights blocks.
func TestExaProviderParsesSSEResults(t *testing.T) {
	var gotMethod, gotAccept string
	var gotBody map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotAccept = r.Header.Get("Accept")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("request body is not JSON: %v", err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte(exaSSEBody))
	}))
	defer srv.Close()

	p := NewExaProvider(srv.URL)
	items, err := p.Search(context.Background(), "rust async", 4)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if !strings.Contains(gotAccept, "application/json") || !strings.Contains(gotAccept, "text/event-stream") {
		t.Errorf("Accept = %q, want both application/json and text/event-stream", gotAccept)
	}
	if gotBody["jsonrpc"] != "2.0" || gotBody["method"] != "tools/call" {
		t.Errorf("JSON-RPC envelope = %v", gotBody)
	}
	params, _ := gotBody["params"].(map[string]interface{})
	if params["name"] != "web_search_exa" {
		t.Errorf("params.name = %v, want web_search_exa", params["name"])
	}
	args, _ := params["arguments"].(map[string]interface{})
	if args["query"] != "rust async" {
		t.Errorf("arguments.query = %v", args["query"])
	}
	if n, _ := args["numResults"].(float64); int(n) != 4 {
		t.Errorf("arguments.numResults = %v, want 4", args["numResults"])
	}

	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2: %+v", len(items), items)
	}
	first := items[0]
	if first.Title != "First Result" || first.URL != "https://one.example/a" {
		t.Errorf("items[0] = %+v", first)
	}
	if first.Snippet != "First highlight line. Second highlight line." {
		t.Errorf("items[0].Snippet = %q", first.Snippet)
	}
	if first.Author != "Jane Roe" {
		t.Errorf("items[0].Author = %q", first.Author)
	}
	if first.PublishedAt == nil || first.PublishedAt.Year() != 2025 {
		t.Errorf("items[0].PublishedAt = %v", first.PublishedAt)
	}
	if first.Source != "exa" || first.Type != "web" {
		t.Errorf("items[0] source/type = %q/%q", first.Source, first.Type)
	}
	if first.CitationID != "web:one.example" {
		t.Errorf("items[0].CitationID = %q", first.CitationID)
	}
	second := items[1]
	if second.Title != "Second Result" || second.URL != "https://two.example/b" || second.Snippet != "Other snippet." {
		t.Errorf("items[1] = %+v", second)
	}
	if p.Name() != "exa" {
		t.Errorf("Name() = %q", p.Name())
	}
}

// TestExaProviderRateLimitFlagOnHTTP200 is the S5 quirk: Exa reports a rate
// limit as HTTP 200 with an ai.exa/rateLimited flag, never as a 429. The
// provider must surface that as a RateLimitError.
func TestExaProviderRateLimitFlagOnHTTP200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte("data: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"content\":[{\"type\":\"text\",\"text\":\"Rate limit exceeded\"}],\"isError\":true,\"_meta\":{\"ai.exa/rateLimited\":true}}}\n\n"))
	}))
	defer srv.Close()

	p := NewExaProvider(srv.URL)
	_, err := p.Search(context.Background(), "q", 3)
	var rl *RateLimitError
	if !errors.As(err, &rl) {
		t.Fatalf("err = %v, want *RateLimitError", err)
	}
}

// TestExaProviderPlainJSONResponse: the Accept header allows a plain JSON
// answer too; the provider must parse it without the SSE framing.
func TestExaProviderPlainJSONResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"Title: Only\nURL: https://solo.example/p\nHighlights:\nSolo snippet."}],"isError":false}}`))
	}))
	defer srv.Close()

	p := NewExaProvider(srv.URL)
	items, err := p.Search(context.Background(), "q", 3)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(items) != 1 || items[0].Title != "Only" || items[0].URL != "https://solo.example/p" {
		t.Fatalf("items = %+v", items)
	}
}

// TestExaProviderJSONRPCError: a JSON-RPC error object is an ordinary
// failure, not a silent empty result.
func TestExaProviderJSONRPCError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"jsonrpc":"2.0","id":1,"error":{"code":-32000,"message":"boom"}}`))
	}))
	defer srv.Close()

	p := NewExaProvider(srv.URL)
	_, err := p.Search(context.Background(), "q", 3)
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err = %v, want the JSON-RPC error message", err)
	}
}
