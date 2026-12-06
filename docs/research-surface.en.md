[Español](research-surface.md) | [English](research-surface.en.md)

# Research surface

The MCP resource `agent-guide://sourcerudder/wire-contract` documents the stable
wire contract through `resources/list` and `resources/read`. Search responses
keep JSON arrays for `results`, `sourcesUsed`, `warnings`, and `errors`;
`results` is never `null`.

## Tool groups

| Group | Tool names |
|---|---|
| Search | `search_web`, `search_news`, `search_doc_oficial`, `search_local_index`, `search_github`, `search_github_pr`, `search_github_issue`, `search_stackoverflow`, `search_npm`, `search_nuget`, `search_pypi`, `search_docker_hub`, `search_academic`, `search_reddit`, `search_youtube`, `search_images`, `search_tech_news` |
| Fetch and validate | `fetch_url`, `fetch_and_extract`, `fetch_youtube_transcript`, `extract_structured`, `validate_url`, `check_link_status` |
| Synthesis | `summarize_results`, `deep_research`, `compare_sources` |
| Stateful utilities | `get_cached`, `invalidate_cache`, `get_search_history`, `get_current_date` |

## Available today

| Surface | Verified state |
|---|---|
| MCP server | 30 registered tools over `stdio` and authenticated HTTP. |
| Search | 17 source-specific tools with caller-chosen page size and cursor paging. |
| Retrieval | URL validation, redirect/DNS checks, extraction, retries, and explicit blocked/failure outcomes. |
| Local research | Immutable operator-curated JSON corpus with no crawling or network fallback. |
| Operations | Prometheus metrics, health endpoint, Docker Compose, Kubernetes, and systemd assets. |
| Distribution | Public 3.0.0 archives and GHCR image with checksums, SBOM, provenance, and attestations. |

Connectors include SearXNG, the keyless hosted web providers Keenable and Exa
(the `search_web` fan-out; see [architecture](architecture.en.md)), GitHub, Stack
Overflow, npm, NuGet, PyPI, Docker Hub, and the official-documentation
registry. Relevant strategy IDs remain stable across tools, including
`official_doc_registry_search`, `official_doc_web_fallback`,
`local_index_lexical`, and `local_index_unavailable`.

## Paging and token savings

Every search keeps its full result set server-side and returns one page plus
`resultSetId`, `total` and, while results remain, an opaque `nextCursor`. Pass
it back as `cursor` to read the next page without a new upstream request (a
cursor only works with the tool that issued it). Choose `format=compact` with
`detail=titles`, `snippets` or `full` to get one `title | url | snippet` line
per result instead of JSON; `structuredContent` always carries the full response.
Failed calls return `isError: true` with a readable message.

```json
{"name": "search_web", "arguments": {"query": "golang context cancellation", "maxResults": 20, "format": "compact", "detail": "titles"}}
{"name": "search_web", "arguments": {"query": "golang context cancellation", "cursor": "<nextCursor>", "format": "compact"}}
```

See [Configuration](configuration.en.md#result-sets-and-paging) and the
[before/after measurement](quality/search-result-quality-measurement.md).

## Control without black-box claims

- External searches still contact the providers you configure; self-hosted does
  not mean every request remains inside your network. With the default
  `WEB_PROVIDERS` (`searxng,keenable,exa`), every `search_web` query is also
  sent to the third-party services Keenable and Exa; set
  `WEB_PROVIDERS=searxng` to keep `search_web` on SearXNG only.
- Local synthesis is deterministic grouping, comparison, and summarization, not
  an undisclosed LLM call.
- The local index reads one validated corpus and never crawls your filesystem.
- URL retrieval validates redirect hops and resolved targets to reduce SSRF
  exposure while preserving explicit blocked and degraded states.
