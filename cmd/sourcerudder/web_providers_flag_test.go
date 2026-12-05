package main

import (
	"flag"
	"strings"
	"testing"
)

// TestWebProvidersFlagDefault (S7): one flag configures the search_web
// providers; the default enables SearXNG plus both keyless hosted providers
// and the env var is documented in the help text.
func TestWebProvidersFlagDefault(t *testing.T) {
	f := flag.Lookup("web-providers")
	if f == nil {
		t.Fatal("flag -web-providers is not registered")
	}
	if f.DefValue != "searxng,keenable,exa" {
		t.Errorf("default = %q, want searxng,keenable,exa", f.DefValue)
	}
	if !strings.Contains(f.Usage, "WEB_PROVIDERS") {
		t.Errorf("help text must name the WEB_PROVIDERS env var; got %q", f.Usage)
	}
	// S9: the operator must be told plainly that enabled providers receive
	// the queries (they leave the LAN to third-party services).
	if !strings.Contains(strings.ToLower(f.Usage), "third-party") {
		t.Errorf("help text must state queries go to third-party services; got %q", f.Usage)
	}
}
