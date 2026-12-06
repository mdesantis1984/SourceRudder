package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/mdesantis1984/SourceRudder/internal/auth"
	"github.com/mdesantis1984/SourceRudder/internal/cache"
	"github.com/mdesantis1984/SourceRudder/internal/connectors"
	"github.com/mdesantis1984/SourceRudder/internal/fetch"
	"github.com/mdesantis1984/SourceRudder/internal/mcp"
	"github.com/mdesantis1984/SourceRudder/internal/observability"
	"github.com/mdesantis1984/SourceRudder/internal/resultset"
	"github.com/mdesantis1984/SourceRudder/internal/search"
	"github.com/mdesantis1984/SourceRudder/internal/synthesis"
	"github.com/mdesantis1984/SourceRudder/internal/youtube"
)

var (
	transport      = flag.String("transport", "stdio", "Transport mode: stdio or http")
	httpAddr       = flag.String("http-addr", ":8080", "HTTP server address")
	searxngURL     = flag.String("searxng-url", envDefault("SEARXNG_URL", "http://localhost:8888"), "SearXNG URL (env: SEARXNG_URL)")
	cacheTTL       = flag.Int("cache-ttl", 300, "In-process cache TTL in seconds")
	fetchTimeoutMs = flag.Int("fetch-timeout-ms", 30000, "Fetch timeout in milliseconds")
	authKey        = flag.String("auth-key", "", "API key for authentication (optional)")
	// Deprecated no-op compatibility flags. Reddit search is now served only by
	// the configured SearXNG instance and never calls Reddit's API directly.
	redditUserAgent = flag.String("reddit-user-agent", envDefault("REDDIT_USER_AGENT", ""), "Deprecated no-op; search_reddit uses SearXNG")
	redditBaseURL   = flag.String("reddit-base-url", envDefault("REDDIT_BASE_URL", ""), "Deprecated no-op; search_reddit uses SearXNG")
	localIndexPath  = flag.String("local-index-path", "", "Read-only local index corpus path (env: LOCAL_INDEX_PATH)")

	// Keyless hosted web-search providers queried concurrently with SearXNG
	// by search_web. No API key is read for any of them.
	webProviders = flag.String("web-providers", envDefault("WEB_PROVIDERS", "searxng,keenable,exa"), "Comma-separated search_web providers: searxng, keenable, exa; each can be removed and duplicate names are ignored; a list with no valid provider falls back to the default searxng,keenable,exa; search_web sends the query to every enabled third-party service (env: WEB_PROVIDERS)")

	// Result-set store: every search keeps its full result list server-side
	// so callers can page it with cursor/nextCursor.
	resultSetTTL        = flag.Int("result-set-ttl", envInt("RESULT_SET_TTL", 900), "Seconds a stored result set stays pageable (env: RESULT_SET_TTL)")
	resultSetMaxSets    = flag.Int("result-set-max-sets", envInt("RESULT_SET_MAX_SETS", resultset.DefaultMaxSets), "Maximum stored result sets; oldest are evicted first (env: RESULT_SET_MAX_SETS)")
	resultSetMaxResults = flag.Int("result-set-max-results", envInt("RESULT_SET_MAX_RESULTS", resultset.DefaultMaxResults), "Maximum results stored across all sets (env: RESULT_SET_MAX_RESULTS)")
)

// envDefault returns the value of the named environment variable when
// it is set and non-empty, otherwise the fallback. It lets operators
// configure the Reddit connector through environment variables without
// changing the command line, following the same env-flag convention
// used elsewhere in SourceRudder's existing flags.
func envDefault(name, fallback string) string {
	if v, ok := os.LookupEnv(name); ok && v != "" {
		return v
	}
	return fallback
}

// envInt returns the int value of the named environment variable when
// it is set, non-empty, and parses cleanly; otherwise the fallback.
// Operators configure FETCH_TIMEOUT_MS / FETCH_MAX_REDIRECTS /
// FETCH_MAX_ATTEMPTS through the deployment manifests; this helper
// closes the gap between the manifests and the FetcherService config.
func envInt(name string, fallback int) int {
	v, ok := os.LookupEnv(name)
	if !ok || v == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return parsed
}

// envDuration returns the Go duration (e.g. "90s", "48h") in the named
// environment variable when it is set, parses cleanly, and is positive;
// otherwise the fallback.
func envDuration(name string, fallback time.Duration) time.Duration {
	v, ok := os.LookupEnv(name)
	if !ok || v == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(v)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

// buildYouTubeConfig returns the transcript service config from the
// YTDLP_* / YOUTUBE_* env vars and whether the service is enabled.
// YOUTUBE_TRANSCRIPTS=off disables it so the YouTube tool reports
// youtube_unavailable and fetch_url keeps its generic behavior.
func buildYouTubeConfig() (youtube.Config, bool) {
	if strings.EqualFold(strings.TrimSpace(envDefault("YOUTUBE_TRANSCRIPTS", "")), "off") {
		return youtube.Config{}, false
	}
	return youtube.Config{
		Binary:          envDefault("YTDLP_PATH", "yt-dlp"),
		JSRuntimes:      envDefault("YTDLP_JS_RUNTIMES", ""),
		POTBaseURL:      envDefault("YOUTUBE_POT_BASE_URL", ""),
		FetchPOT:        envDefault("YOUTUBE_FETCH_POT", ""),
		DefaultLanguage: envDefault("YOUTUBE_DEFAULT_LANGUAGE", ""),
		WorkDir:         envDefault("YOUTUBE_WORK_DIR", ""),
		CacheTTL:        envDuration("YOUTUBE_CACHE_TTL", youtube.DefaultCacheTTL),
		BlockCooldown:   envDuration("YOUTUBE_BLOCK_COOLDOWN", youtube.DefaultBlockCooldown),
		Timeout:         envDuration("YTDLP_TIMEOUT", youtube.DefaultTimeout),
	}, true
}

// buildYouTubeConnector returns the search_youtube connector. With a yt-dlp
// service it searches YouTube directly and keeps SearXNG as the fallback;
// with nil (YOUTUBE_TRANSCRIPTS=off) it is SearXNG-only, as before.
func buildYouTubeConnector(searxngURL string, cacheSvc *cache.Service, svc *youtube.Service) *connectors.YouTubeConnector {
	c := connectors.NewYouTubeConnector(searxngURL, cacheSvc)
	if svc != nil {
		c.SetDirectSearch(svc)
	}
	return c
}

// buildFetchConfig returns the FetcherService config, layering the
// deployment-provided FETCH_* env vars under the flag values. The
// flag values win when both are set so an operator's CLI override
// always takes precedence. The defaults match the values already
// documented in deploy/kubernetes/deployment.yaml and
// deploy/systemd/sourcerudder.service so a misconfigured pod still boots.
func buildFetchConfig(flagTimeoutMs int) fetch.Config {
	timeoutMs := envInt("FETCH_TIMEOUT_MS", 30000)
	if flagTimeoutMs > 0 {
		timeoutMs = flagTimeoutMs
	}
	return fetch.Config{
		UserAgent:    envDefault("FETCH_USER_AGENT", fetch.DefaultUserAgent),
		TimeoutMs:    timeoutMs,
		MaxRedirects: envInt("FETCH_MAX_REDIRECTS", 5),
		MaxAttempts:  envInt("FETCH_MAX_ATTEMPTS", 3),
		BaseBackoff:  200 * time.Millisecond,
	}
}

// buildResultSetConfig converts the result-set flag values into the store
// config. Non-positive values fall back to the defaults (15 minutes, 64 sets,
// 2,000 results) so a bad override never disables paging.
func buildResultSetConfig(ttlSeconds, maxSets, maxResults int) resultset.Config {
	cfg := resultset.DefaultConfig()
	if ttlSeconds > 0 {
		cfg.TTL = time.Duration(ttlSeconds) * time.Second
	}
	if maxSets > 0 {
		cfg.MaxSets = maxSets
	}
	if maxResults > 0 {
		cfg.MaxResults = maxResults
	}
	return cfg
}

func resolveLocalIndexPath(flagValue string) string {
	if path := strings.TrimSpace(flagValue); path != "" {
		return path
	}
	return strings.TrimSpace(envDefault("LOCAL_INDEX_PATH", ""))
}

// authKeyEnvVar is the environment variable read when the operator
// does not pass -auth-key on the command line. Promoting the value
// out of an env var keeps the secret out of argv (ps aux / process
// listings and shell history.
const authKeyEnvVar = "SOURCERUDDER_AUTH_KEY"

// resolveAuthKey layers the SOURCERUDDER_AUTH_KEY env var under the
// explicit -auth-key flag value. The explicit flag wins when both
// are set so an operator's CLI override is never silently dropped.
//
// The flag value is preserved verbatim (no trimming) so existing
// scripts that pass a literal key keep working — a trailing newline
// inside the flag is the operator's choice. The env value IS trimmed
// because secrets files routinely carry trailing newlines and shell
// exports routinely carry leading whitespace; a key that fails every
// validator comparison because of a stray byte is a silent outage.
//
// When both inputs are empty (or whitespace-only on the env side)
// the helper returns an empty string so auth.NewValidator produces
// the documented fail-closed validator — the no-bypass contract
// already in internal/auth/auth.go.
func resolveAuthKey(flagValue string) string {
	if flagValue != "" {
		return flagValue
	}
	raw, ok := os.LookupEnv(authKeyEnvVar)
	if !ok {
		return ""
	}
	return strings.TrimSpace(raw)
}

// resolveWebProviders parses the -web-providers / WEB_PROVIDERS list.
// Unknown names are logged and ignored; when nothing valid is left (for
// example "," or only typos) it logs that and falls back to the default
// searxng,keenable,exa instead of silently answering every search_web call
// with an empty response.
func resolveWebProviders(list string) (bool, []connectors.WebProvider) {
	searxngEnabled, providers, unknown := connectors.BuildWebProviders(list)
	for _, name := range unknown {
		log.Printf("[main] unknown web provider %q in -web-providers / WEB_PROVIDERS; ignored", name)
	}
	if !searxngEnabled && len(providers) == 0 {
		log.Printf("[main] -web-providers / WEB_PROVIDERS %q enables no provider; falling back to the default searxng,keenable,exa", list)
		searxngEnabled, providers, _ = connectors.BuildWebProviders("searxng,keenable,exa")
	}
	return searxngEnabled, providers
}

func main() {
	flag.Parse()
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("=== SourceRudder Starting ===")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cacheSvc := cache.NewService(*cacheTTL)
	fetchSvc := fetch.NewFetcherServiceWithConfig(buildFetchConfig(*fetchTimeoutMs))
	synthSvc := synthesis.NewService()
	// One Metrics instance is wired into both surfaces: the package-level
	// default (so connectors that call observability.Default().Record... hit
	// it) and the MCP server (so /metrics serves the same registry). Two
	// independent registries would silently drop every counter on the floor.
	met := observability.New()
	observability.SetDefault(met)
	observability.InitTracing("sourcerudder")
	authValidator := auth.NewValidator(resolveAuthKey(*authKey))

	history := cache.NewHistoryService(100)

	cm := search.NewConnectorManager(cacheSvc)
	planner := search.NewPlanner()
	webConnector := connectors.NewWebConnector(*searxngURL, cacheSvc)
	searxngEnabled, hostedProviders := resolveWebProviders(*webProviders)
	// search_web fans out to SearXNG plus the hosted providers; every other
	// SearXNG-backed tool (including search_doc_oficial via the plain
	// webConnector below) keeps its previous behavior.
	cm.Register(connectors.NewFanoutWebConnector(webConnector, searxngEnabled, hostedProviders...))
	cm.Register(connectors.NewOfficialDocsConnector(webConnector))
	cm.Register(connectors.NewGitHubConnector("", cacheSvc))
	cm.Register(connectors.NewStackOverflowConnector(cacheSvc))
	cm.Register(connectors.NewNPMConnector(cacheSvc))
	cm.Register(connectors.NewNuGetConnector(cacheSvc))
	cm.Register(connectors.NewPyPIConnector(cacheSvc))
	cm.Register(connectors.NewDockerHubConnector(cacheSvc))
	cm.Register(connectors.NewAcademicConnector(*searxngURL, cacheSvc))
	cm.Register(connectors.NewRedditConnector(connectors.RedditConfig{SearxngURL: *searxngURL}, cacheSvc))
	var ytService *youtube.Service
	if cfg, enabled := buildYouTubeConfig(); enabled {
		ytService = youtube.NewService(cfg, nil)
	}
	cm.Register(buildYouTubeConnector(*searxngURL, cacheSvc, ytService))
	cm.Register(connectors.NewImagesConnector(*searxngURL, cacheSvc))
	newsConnector := connectors.NewNewsConnector(*searxngURL, cacheSvc)
	newsConnector.SetGoogleNewsRSS(connectors.GoogleNewsRSSURL)
	cm.Register(newsConnector)
	cm.Register(connectors.NewTechNewsConnector(cacheSvc, connectors.TechNewsConfig{}))
	if path := resolveLocalIndexPath(*localIndexPath); path != "" {
		localIndex, err := connectors.NewLocalIndexConnector(path)
		if err != nil {
			log.Fatalf("Failed to load local index: %v", err)
		}
		cm.Register(localIndex)
	}

	server := mcp.NewServer(cm, planner, *transport, *httpAddr, *searxngURL, *cacheTTL, *fetchTimeoutMs, fetchSvc, synthSvc, authValidator, met, history)
	server.SetResultSetStore(resultset.New(buildResultSetConfig(*resultSetTTL, *resultSetMaxSets, *resultSetMaxResults)))
	if ytService != nil {
		server.SetYouTubeService(ytService)
	}
	var trans mcp.Transport
	switch *transport {
	case "stdio":
		trans = mcp.NewSTDIOTransport(server)
	case "http":
		trans = mcp.NewHTTPTransport(*httpAddr, server)
	default:
		log.Fatalf("Unknown transport mode: %s", *transport)
	}
	if *transport == "stdio" {
		log.Printf("SourceRudder running with %s transport", trans.Name())
		if err := trans.Start(ctx); err != nil {
			log.Fatalf("Failed to start transport: %v", err)
		}
		return
	}
	if err := trans.Start(ctx); err != nil {
		log.Fatalf("Failed to start transport: %v", err)
	}
	log.Printf("SourceRudder running with %s transport", trans.Name())
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan
	log.Println("Shutdown signal received")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := trans.Stop(shutdownCtx); err != nil {
		log.Printf("Transport shutdown error: %v", err)
	}
	log.Println("=== SourceRudder Stopped ===")
}
