<p align="center">
  <img src="docs/assets/brand/sourcerudder-hero-amanecer.png" width="100%" alt="SourceRudder Amanecer cover: a robot facing a sunrise over the horizon, with the tagline Steer every search. See every source. and the labels 30 MCP tools, 17 search surfaces, and No API keys.">
</p>

# SourceRudder

> **Give AI agents evidence they can inspect, not another opaque answer.**

A self-hosted, MCP-native research gateway that brings search, safe retrieval,
local synthesis, caching, history, and operator-curated knowledge behind one
stable interface.

[Documentation](docs/mcp-clients.en.md) · [Install](#use-it-from-an-agent) · [Architecture](docs/architecture.en.md) · [Español](README.md) | [English](README.en.md)

<p align="center">
  <a href="https://github.com/mdesantis1984/SourceRudder/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/mdesantis1984/SourceRudder/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-334155"></a>
  <img alt="Docker Compose" src="https://img.shields.io/badge/docker--compose-2496ED?logo=docker&logoColor=white">
</p>
<p align="center">
  <a href="https://github.com/mdesantis1984/SourceRudder/releases/tag/v3.1.0"><img alt="Release 3.1.0" src="https://img.shields.io/badge/release-v3.1.0-455a64"></a>
  <img alt="Go 1.27.4" src="https://img.shields.io/badge/Go-1.27.4-455a64?logo=go&logoColor=white">
</p>
<p align="center">
  <img alt="30 MCP tools" src="https://img.shields.io/badge/MCP_tools-30-6a1b9a">
  <img alt="17 search tools" src="https://img.shields.io/badge/search_tools-17-6a1b9a">
</p>

Built for developers who run MCP-capable coding agents, technical copilots, and
internal research automation.

## Problem and differentiator

One answer provider in front of an agent controls the entire research path: what
is searched, what is retrieved, and what evidence the agent ever sees.
SourceRudder keeps that path self-hosted and inspectable, for any workflow where
the **route to the evidence matters as much as the answer**.

- **Evidence, not verdicts.** Every tool returns stable result arrays, source
  metadata, strategy IDs, warnings, errors, cache state, and explicit partial
  outcomes, so a downstream agent can decide whether to continue, retry,
  degrade, or stop ([research surface](docs/research-surface.en.md)).
- **Governable routing.** Self-hosted routing, authenticated HTTP, local
  `stdio`, SSRF-bounded fetch behavior, observable metrics, and an optional
  immutable local corpus ([architecture](docs/architecture.en.md)).
- **No black-box claims.** External searches still contact the providers you
  configure; with the default `WEB_PROVIDERS`, `search_web` also queries the
  third-party services Keenable and Exa. Local synthesis is deterministic, not
  an undisclosed LLM call ([boundaries](docs/research-surface.en.md#control-without-black-box-claims)).

### Why SourceRudder

| What your agent needs | What SourceRudder provides |
|---|---|
| More than one generic search box | Purpose-built tools for code, packages, official docs, academia, communities, media, news, images, and the web. |
| Evidence it can reason about | Stable result arrays, source metadata, strategy IDs, warnings, errors, cache state, and explicit partial outcomes. |
| A research layer you can govern | Self-hosted routing, authenticated HTTP, local `stdio`, bounded fetch behavior, observable metrics, and an optional immutable local corpus. |

## Status

The latest published tag is `v3.1.0`. Each state below is kept apart on purpose.

**Implemented** (code on this branch):

- 30 MCP tools over `stdio` and authenticated HTTP: 17 source-specific search
  tools, bounded fetch and extraction, deterministic synthesis, and stateful
  utilities ([research surface](docs/research-surface.en.md)).
- `search_web` fan-out: the query goes to SearXNG, Keenable, and Exa in
  parallel and the answers are merged, interleaved and deduplicated by
  canonical URL. The provider list is `WEB_PROVIDERS` / `-web-providers`
  (default `searxng,keenable,exa`); no API key is read. A failed or
  rate-limited provider is skipped for a cool-down and never fails the call.
  Only `search_web` fans out; `search_doc_oficial` and the other tools keep
  their single backend ([configuration](docs/configuration.en.md)).
- Server-side result sets with cursor paging and compact text formats for
  token savings ([paging](docs/research-surface.en.md#paging-and-token-savings)).
- Optional immutable local-index corpus, Prometheus metrics, and Docker
  Compose, Kubernetes, and systemd deployment assets ([deployment](docs/deployment.en.md)).

**Verified** (observed, with the evidence in the linked documents):

- 30 registered tools and the guide resource over `stdio` and authenticated
  HTTP, with stable strategy IDs ([research surface](docs/research-surface.en.md#available-today),
  [MCP clients](docs/mcp-clients.en.md)).
- Before/after cost and quality measurement of the search responses on a fixed
  corpus ([measurement](docs/quality/search-result-quality-measurement.md)).

**Published:**

- GitHub release `v3.1.0` with public archives and a GHCR image, with
  checksums, SBOM, provenance, and attestations, including the `search_web`
  fan-out above. SourceRudder 2.0.0 was the first public release under this
  name ([changelog](CHANGELOG.en.md)).

**Planned or not released:**

- Nothing right now: `v3.1.0` includes everything described above.

## Quick proof

Prerequisites: Go 1.27.4+, Docker, and Docker Compose v2.

### Try it locally

```bash
git clone https://github.com/mdesantis1984/SourceRudder.git
cd SourceRudder
cp .env.example .env
# Set independent SOURCERUDDER_AUTH_KEY and SEARXNG_SECRET values in .env.
docker compose up --build -d
curl -fsS http://127.0.0.1:8080/healthz
docker compose logs -f sourcerudder
```

Success signal: `/healthz` answers, Compose shows the `sourcerudder` service
running on `127.0.0.1:${SOURCERUDDER_PORT:-8080}`, and an MCP `tools/list`
through [an MCP client](docs/mcp-clients.en.md) returns 30 tools. Stop it with
`docker compose down`. To build, test, or run without Compose, see the
[development guide](docs/development.en.md).

## Local QA environment

```bash
export QA_AUTH_KEY="$(openssl rand -hex 32)"
make qa-build
make qa-up
make qa-smoke
make qa-down
```

The isolated QA stack publishes only to loopback and remains separate from the
quickstart Compose project. The optional `.env.qa` file is dev-only; never place
production credentials in it.

## Architecture flow

### Request path

An MCP client calls one of the 30 tools; routing picks the connector. Only
`search_web` fans out: SearXNG, Keenable, and Exa receive the query in
parallel and the merged, deduplicated evidence returns with per-provider
warnings. A failed or rate-limited provider is skipped for a cool-down and
never fails the call. Query text reaches those third-party services unless the
operator sets `WEB_PROVIDERS=searxng`. Full detail: [architecture](docs/architecture.en.md).

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "ui-sans-serif, system-ui, sans-serif", "lineColor": "#6e7781", "textColor": "#1f2328", "edgeLabelBackground": "#ffffff"}}}%%
flowchart LR
    agent(["AI agent"]) -->|"MCP stdio / HTTP"| server["SourceRudder"]
    server --> route["Intent and source routing"]
    route -->|"search_web, parallel"| sx["SearXNG"]
    route -->|"search_web, parallel"| kn["Keenable"]
    route -->|"search_web, parallel"| exa["Exa"]
    route --> direct["Direct providers"]
    route --> fetch["Safe fetch and extraction"]
    route --> local[("Local index")]
    sx --> ev["Structured evidence"]
    kn -.->|"cool-down on failure"| ev
    exa -.->|"cool-down on failure"| ev
    direct --> ev
    fetch --> ev
    local --> ev
    ev --> agent

    subgraph fan ["search_web fan-out"]
        sx
        kn
        exa
    end

    classDef actor fill:#d0d7de,stroke:#57606a,color:#1f2328
    classDef client fill:#9ec5fe,stroke:#2f6fcb,color:#0b1f3a
    classDef service fill:#cbb8f5,stroke:#6f42c1,color:#24103f
    classDef provider fill:#ffd88a,stroke:#b7791f,color:#3a2600
    classDef data fill:#8fd6c4,stroke:#1a7f64,color:#06261f
    class agent actor
    class server client
    class route,fetch service
    class sx,kn,exa,direct provider
    class local,ev data
```

## Use it from an agent

The repository ships one portable skill, [`skill/sourcerudder`](skill/sourcerudder/SKILL.md),
that teaches an AI coding agent to deploy, connect, verify, and upgrade
SourceRudder. Install it once by linking it into the skills folder of your
agent, from the repository root:

```bash
mkdir -p ~/.claude/skills && ln -s "$PWD/skill/sourcerudder" ~/.claude/skills/sourcerudder   # Claude Code
mkdir -p ~/.codex/skills  && ln -s "$PWD/skill/sourcerudder" ~/.codex/skills/sourcerudder    # Codex CLI
mkdir -p ~/.agents/skills && ln -s "$PWD/skill/sourcerudder" ~/.agents/skills/sourcerudder   # tools that read ~/.agents/skills
```

For any other agent, copy `skill/sourcerudder/SKILL.md` and the
`skill/sourcerudder/references/` folder into the place where that agent loads
skills or instructions.

Then give the agent this one prompt:

```text
Use the sourcerudder skill to deploy SourceRudder for me. First ask me on which
machine to deploy and whether to use Docker Compose or systemd. Then, in this
order: check the prerequisites on that machine and tell me what is missing;
create the secrets the service needs without printing any value, in a file only
I can read; start the service and verify it (the health endpoint, an MCP
initialize, tools/list with 30 tools, and one search_web call); connect my MCP
client as the skill describes; and finish with a report of each check and its
result, including what you could not verify. Never print or commit a key or
token. Do not change anything outside the repository clone, the deployment
folder, and the skills folder of the agent you run in. Stop and ask me before
exposing a port beyond loopback.
```

## Capabilities and limits

| Capability | Evidence | Limit |
|---|---|---|
| 30 MCP tools over `stdio` and authenticated HTTP | [MCP clients](docs/mcp-clients.en.md) | Expose HTTP only through a private network or a TLS reverse proxy ([Security](SECURITY.en.md)). |
| 17 search tools with server-side result sets and cursor paging | [Research surface](docs/research-surface.en.md) | A cursor only works with the tool that issued it; sets are per process, in memory, with a 15-minute TTL. |
| `search_web` fan-out to SearXNG, Keenable, and Exa (`WEB_PROVIDERS`, default `searxng,keenable,exa`; no API key read) | [Configuration](docs/configuration.en.md) | Query text goes to those third-party services unless the operator sets `WEB_PROVIDERS=searxng`. A failed provider is skipped for a cool-down. Published in `v3.1.0`. |
| Bounded retrieval with SSRF controls on redirects and resolved targets | [Architecture](docs/architecture.en.md#contract-and-safety-boundaries) | Public URLs only; explicit blocked and degraded states instead of silent retries. |
| Optional read-only local index | [Configuration](docs/configuration.en.md#search-backends-and-local-index) | One validated JSON corpus; no crawling, no web fallback. |
| Deterministic local synthesis | [Research surface](docs/research-surface.en.md) | Grouping, comparison, and summarization only; no undisclosed LLM call. |
| Prometheus metrics, health endpoint, Compose, Kubernetes, and systemd assets | [Deployment](docs/deployment.en.md), [Operations](docs/operations.en.md) | Published ports bind to loopback; a healthy process does not prove every provider is healthy. |

## Explore the repository

Evaluate it with the [quick proof](#quick-proof), connect it with the
[MCP client guide](docs/mcp-clients.en.md), operate it starting from
[deployment](docs/deployment.en.md), and extend it through
[Contributing](CONTRIBUTING.en.md) with an approved issue.

| Path | What is there |
|---|---|
| [`cmd/`](cmd/sourcerudder/) | Binary entry point: flags, transports, and service wiring |
| [`internal/`](internal/) | Connectors (including the `search_web` fan-out), MCP server, fetch, cache, and search planning |
| [`pkg/`](pkg/types/) | Public Go request and response types |
| [`skill/`](skill/sourcerudder/SKILL.md) | Portable agent skill to deploy, connect, verify, and upgrade SourceRudder |
| [`docs/`](docs/architecture.en.md) | [Architecture](docs/architecture.en.md), [research surface](docs/research-surface.en.md), [configuration](docs/configuration.en.md), [deployment](docs/deployment.en.md), [operations](docs/operations.en.md), [MCP clients](docs/mcp-clients.en.md), [development](docs/development.en.md), [brand and community recognition](docs/brand.en.md), [quality](docs/quality/search-result-quality-measurement.md), [legal](docs/legal/README.en.md) |
| [`deploy/`](deploy/) | Compose quality stack, Kubernetes, systemd, and YouTube transcript assets |
| [`configs/`](configs/) | Example configuration and local-index corpus |
| [`scripts/`](scripts/) · [`tests/`](tests/) | Quality baseline, release gate, brand exporter, and QA checks |
| [`MIGRATION-TO-2.0.md`](MIGRATION-TO-2.0.en.md) | Migration from the historical IA_Buscar line |
| [`CONTRIBUTING.md`](CONTRIBUTING.en.md) | Development workflow and tests |
| [`SECURITY.md`](SECURITY.en.md) · [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.en.md) · [`CHANGELOG.md`](CHANGELOG.en.md) · [`ACKNOWLEDGEMENTS.md`](ACKNOWLEDGEMENTS.en.md) | Policies, history, and acknowledgements |

## License and release

SourceRudder and the historical IA_Buscar line are distributed under the
[MIT License](LICENSE) (copyright 2026 ThisCloud Services). MIT permits
commercial and non-commercial use, modification, redistribution, sublicensing,
and sale subject to preserving its copyright and permission notice. The
repository is public and `v3.1.0` is the latest published GitHub release, with
the `search_web` fan-out included.

---

<p align="center"><strong>Steer every search. See every source.</strong></p>
