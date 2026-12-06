# Troubleshooting

Every item comes from `docs/operations.en.md`, `docs/mcp-clients.en.md`,
`docs/configuration.en.md` or `docs/deployment.en.md`.

| Symptom | Cause | What to do |
|---|---|---|
| `401` on `/mcp` or `/metrics` | Missing or wrong `SOURCERUDDER_AUTH_KEY`; empty key fails closed | Export the key to the client process; never weaken authentication |
| `/healthz` answers but searches return empty or `partial:true` | Provider degradation, not an MCP failure: a healthy process does not prove SearXNG or the providers are healthy | Check `strategy`, `warnings`, `errors`; check the SearXNG container and outbound HTTPS |
| `search_web` warning naming `keenable` or `exa` | That hosted provider failed or was rate limited; it is skipped for a cool-down and never fails the call | Expected; results return when the provider recovers. `WEB_PROVIDERS=searxng` disables the hosted providers |
| `search_web` works but Keenable/Exa never appear in `sourcesUsed` | The deployment runs a version before `v3.1.0`: the fan-out shipped in `v3.1.0` | Expected on older versions; upgrade to `v3.1.0` or later |
| Compose refuses the port | `SOURCERUDDER_PORT` or `SEARXNG_PORT` already in use on loopback | Set another loopback port in `.env`; never bind beyond `127.0.0.1` |
| systemd unit refuses to start | `VERSION`, `IMAGE` or root-owned `BINARY_SHA256` does not match the binary | Install the matching release set atomically; verify the archive checksum and attestation again |
| Startup stops with a local-index error | Invalid, symlinked or group/world-writable corpus file | Fix the corpus per `docs/configuration.en.md`, "Search backends and local index"; invalid corpus data stops startup by design |
| `fetch_youtube_transcript` returns `youtube_unavailable` | The yt-dlp host pieces are not installed | Expected without them; install per `docs/deployment.en.md`, "YouTube transcripts", only if the user wants it |
| `youtube_blocked` errors | YouTube rate-limited the server IP; requests pause for a cool-down (15 minutes by default) | Do not retry in a loop and do not try other fetch tools for the same video; wait and try one video |
| Client shows truncated tool output | Client cut text over about 20 KB | Use `format=compact` with `detail=titles`; `structuredContent` always carries the full response |
| Cursor from one tool rejected by another | A cursor only works with the tool that issued it; sets expire after 15 minutes per process | Re-run the original search |

Never fix a problem with `docker compose down --volumes`, by exposing a port
beyond loopback, or by removing authentication.
