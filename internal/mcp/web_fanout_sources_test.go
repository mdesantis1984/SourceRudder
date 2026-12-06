package mcp

import (
	"context"
	"reflect"
	"testing"

	"github.com/mdesantis1984/SourceRudder/pkg/types"
)

// multiSourceConnector is a fakeResultsConnector whose response reports
// several contributing sources, like the web fan-out does.
type multiSourceConnector struct {
	fakeResultsConnector
	sources []string
}

func (m *multiSourceConnector) Search(ctx context.Context, req *types.SearchRequest) (*types.SearchResponse, error) {
	resp := m.build(req)
	resp.SourcesUsed = append([]string(nil), m.sources...)
	return resp, nil
}

// TestSearchHandlerKeepsFanoutSources (S3, S8): when the web fan-out reports
// every contributing provider in sourcesUsed, the search handler must keep
// that list instead of collapsing it to the tool source name.
func TestSearchHandlerKeepsFanoutSources(t *testing.T) {
	fake := &multiSourceConnector{
		fakeResultsConnector: fakeResultsConnector{name: "web", n: 2},
		sources:              []string{"searxng", "keenable", "exa"},
	}
	s := newResultSetServer(t, fake)
	env := mustEnvelope(t, callPaths["HandleToolsCall"], s, "search_web", map[string]interface{}{"query": "q"})
	got := decodeObject(t, []byte(env.text(t)))
	raw, _ := got["sourcesUsed"].([]interface{})
	sources := make([]string, 0, len(raw))
	for _, v := range raw {
		sources = append(sources, v.(string))
	}
	if want := []string{"searxng", "keenable", "exa"}; !reflect.DeepEqual(sources, want) {
		t.Fatalf("sourcesUsed = %v, want %v", sources, want)
	}
}

// TestSearchHandlerStillNormalizesSingleSource pins the pre-fan-out contract:
// a connector reporting one source keeps today's sourcesUsed value, the tool
// source name.
func TestSearchHandlerStillNormalizesSingleSource(t *testing.T) {
	fake := &fakeResultsConnector{name: "web", n: 2}
	s := newResultSetServer(t, fake)
	env := mustEnvelope(t, callPaths["HandleToolsCall"], s, "search_web", map[string]interface{}{"query": "q"})
	got := decodeObject(t, []byte(env.text(t)))
	raw, _ := got["sourcesUsed"].([]interface{})
	if len(raw) != 1 || raw[0] != "web" {
		t.Fatalf("sourcesUsed = %v, want [web]", raw)
	}
}
