package connectors

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/mdesantis1984/SourceRudder/pkg/types"
)

// DefaultWebProviderTimeout bounds each hosted provider call in the
// search_web fan-out. A provider that does not answer within its own timeout
// is skipped for this call; it never delays the call past this bound.
const DefaultWebProviderTimeout = 6 * time.Second

// DefaultWebProviderCooldown is how long a failing, slow or rate-limited
// provider is skipped before it is tried again. A RateLimitError with a
// positive RetryAfter overrides it.
const DefaultWebProviderCooldown = 60 * time.Second

// WebProvider is one keyless hosted search backend queried concurrently with
// SearXNG by the search_web fan-out. Implementations perform exactly one
// upstream request per call and never require an API key.
type WebProvider interface {
	Name() string
	Search(ctx context.Context, query string, maxResults int) ([]types.SearchResultItem, error)
}

// RateLimitError reports that the upstream provider rate-limited us.
// RetryAfter, when positive, is the upstream-provided cool-down.
type RateLimitError struct {
	Provider   string
	RetryAfter time.Duration
}

func (e *RateLimitError) Error() string {
	if e.RetryAfter > 0 {
		return fmt.Sprintf("%s: rate limited (retry after %s)", e.Provider, e.RetryAfter)
	}
	return fmt.Sprintf("%s: rate limited", e.Provider)
}

// parseRetryAfter reads a Retry-After header value in seconds. HTTP dates and
// garbage yield 0 so the caller falls back to the default cool-down.
func parseRetryAfter(value string) time.Duration {
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds <= 0 {
		return 0
	}
	return time.Duration(seconds) * time.Second
}

// webCitationID mirrors the SearXNG items' "web:<domain>" citation style for
// hosted-provider results.
func webCitationID(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Hostname() == "" {
		return "web:unknown"
	}
	return "web:" + u.Hostname()
}
