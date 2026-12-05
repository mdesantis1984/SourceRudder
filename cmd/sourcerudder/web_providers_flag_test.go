package main

import (
	"flag"
	"os"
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
	for _, want := range []string{"duplicate", "falls back"} {
		if !strings.Contains(strings.ToLower(f.Usage), want) {
			t.Errorf("help text must mention %q (duplicates ignored, empty list falls back to the default); got %q", want, f.Usage)
		}
	}
}

// TestResolveWebProvidersFallsBackWhenNothingIsEnabled: a -web-providers
// value with no valid provider must not silently disable search_web; it
// falls back to the default searxng,keenable,exa. A duplicated name queries
// the provider once.
func TestResolveWebProvidersFallsBackWhenNothingIsEnabled(t *testing.T) {
	for _, list := range []string{",", "bogus", "", " , "} {
		searxng, providers := resolveWebProviders(list)
		if !searxng || len(providers) != 2 || providers[0].Name() != "keenable" || providers[1].Name() != "exa" {
			t.Errorf("resolveWebProviders(%q) = searxng=%v providers=%d, want the default searxng,keenable,exa", list, searxng, len(providers))
		}
	}

	// A valid partial list is honored, not replaced by the default.
	searxng, providers := resolveWebProviders("keenable")
	if searxng || len(providers) != 1 || providers[0].Name() != "keenable" {
		t.Errorf("resolveWebProviders(keenable) = searxng=%v providers=%v, want keenable only", searxng, providers)
	}

	// Duplicates collapse to one provider instance.
	searxng, providers = resolveWebProviders("searxng,keenable,keenable")
	if !searxng || len(providers) != 1 || providers[0].Name() != "keenable" {
		t.Errorf("resolveWebProviders(searxng,keenable,keenable) = searxng=%v providers=%d, want keenable once", searxng, len(providers))
	}
}

// TestReadmeEsDocumentsWebProviders (S9): the Spanish README's configuration
// table must document WEB_PROVIDERS and warn that enabled hosted providers
// receive every search_web query (it leaves the LAN to third-party services),
// mirroring README.md.
func TestReadmeEsDocumentsWebProviders(t *testing.T) {
	data, err := os.ReadFile("../../README.es.md")
	if err != nil {
		t.Fatalf("read README.es.md: %v", err)
	}
	readme := string(data)
	if !strings.Contains(readme, "`WEB_PROVIDERS`") {
		t.Error("README.es.md must have a WEB_PROVIDERS row in the configuration table")
	}
	if !strings.Contains(readme, "terceros") {
		t.Error("README.es.md must warn that queries are sent to third-party services (servicios de terceros)")
	}
}
