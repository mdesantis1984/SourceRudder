package connectors

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestKeenableProviderParsesResults covers the documented Keenable public
// search contract: POST {"query","max_results"} with the X-Keenable-Title
// header, response results[] carrying title/url/description/snippet.
func TestKeenableProviderParsesResults(t *testing.T) {
	var gotMethod, gotTitle, gotContentType string
	var gotBody map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotTitle = r.Header.Get("X-Keenable-Title")
		gotContentType = r.Header.Get("Content-Type")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("request body is not JSON: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"results":[
			{"title":"First","url":"https://one.example/a","description":"desc one","snippet":"snippet one"},
			{"title":"Second","url":"https://two.example/b","description":"desc two","snippet":""}
		]}`))
	}))
	defer srv.Close()

	p := NewKeenableProvider(srv.URL)
	items, err := p.Search(context.Background(), "golang generics", 5)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotTitle != "SourceRudder" {
		t.Errorf("X-Keenable-Title = %q, want SourceRudder", gotTitle)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotContentType)
	}
	if gotBody["query"] != "golang generics" {
		t.Errorf("body query = %v", gotBody["query"])
	}
	if n, _ := gotBody["max_results"].(float64); int(n) != 5 {
		t.Errorf("body max_results = %v, want 5", gotBody["max_results"])
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	if items[0].Title != "First" || items[0].URL != "https://one.example/a" || items[0].Snippet != "snippet one" {
		t.Errorf("items[0] = %+v", items[0])
	}
	// An empty snippet falls back to the description.
	if items[1].Snippet != "desc two" {
		t.Errorf("items[1].Snippet = %q, want fallback to description", items[1].Snippet)
	}
	for i, it := range items {
		if it.Source != "keenable" {
			t.Errorf("items[%d].Source = %q, want keenable", i, it.Source)
		}
		if it.Type != "web" {
			t.Errorf("items[%d].Type = %q, want web", i, it.Type)
		}
	}
	if items[0].CitationID != "web:one.example" {
		t.Errorf("items[0].CitationID = %q", items[0].CitationID)
	}
	if p.Name() != "keenable" {
		t.Errorf("Name() = %q", p.Name())
	}
}

// TestKeenableProviderRateLimit maps HTTP 429 (with Retry-After) onto
// RateLimitError so the fan-out can honour the upstream cool-down.
func TestKeenableProviderRateLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	p := NewKeenableProvider(srv.URL)
	_, err := p.Search(context.Background(), "q", 3)
	var rl *RateLimitError
	if !errors.As(err, &rl) {
		t.Fatalf("err = %v, want *RateLimitError", err)
	}
	if rl.RetryAfter.Seconds() != 120 {
		t.Errorf("RetryAfter = %v, want 120s", rl.RetryAfter)
	}
}

// TestKeenableProviderHTTPError keeps a plain upstream failure distinct from
// a rate limit.
func TestKeenableProviderHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	p := NewKeenableProvider(srv.URL)
	_, err := p.Search(context.Background(), "q", 3)
	if err == nil {
		t.Fatal("expected an error for HTTP 502")
	}
	var rl *RateLimitError
	if errors.As(err, &rl) {
		t.Fatalf("HTTP 502 must not be a RateLimitError: %v", err)
	}
}
