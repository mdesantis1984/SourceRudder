---
name: sourcerudder
description: Deploy, connect, verify, operate and upgrade SourceRudder, the self-hosted MCP-native research gateway with 30 tools behind one stable interface. Use when asked to install or deploy SourceRudder, run it with Docker Compose or systemd, connect an MCP client (Claude Code, Claude Desktop, Cursor, OpenCode, Pi, VS Code), verify the MCP contract, configure search_web providers, upgrade it, roll it back, or fix a problem with it. Triggers - SourceRudder, sourcerudder, MCP research gateway, search_web, SearXNG, WEB_PROVIDERS, deploy, install, upgrade, rollback, connect MCP client.
---

# SourceRudder

A self-hosted, MCP-native research gateway: 30 tools for search, safe
retrieval, local synthesis, caching, history, and an optional operator-curated
local index, served over `stdio` or authenticated HTTP. Source of truth for
everything below: the repository's `README.en.md`, `docs/deployment.en.md`,
`docs/configuration.en.md`, `docs/operations.en.md`, `docs/mcp-clients.en.md` and
`docs/release/rollback.en.md`. When this skill and those files differ, the files
win; say so to the user.

## When to use

- Deploy or reinstall SourceRudder on a machine the user chooses, with Docker
  Compose or systemd.
- Connect an MCP client over authenticated HTTP or local `stdio`.
- Verify a running deployment, upgrade it, roll it back, diagnose it.

Do not use it to add a connector or change tool behavior (that is code work:
see `CONTRIBUTING.en.md` and `docs/development.en.md`).

## Hard rules

1. Never print, log, echo, commit or paste into chat a key or token:
   `SOURCERUDDER_AUTH_KEY`, `SEARXNG_SECRET`, or any client credential.
   Generate secrets straight into a file with owner-only permissions; read
   them back into the shell environment, never onto the screen. Never open or
   display an existing `.env` file.
2. Published ports bind to `127.0.0.1`. Never expose the HTTP port beyond
   loopback; external access goes through a reviewed TLS reverse proxy or
   private network only (`SECURITY.en.md`, `docs/deployment.en.md`). Ask before
   anything that widens exposure.
3. Tell the operator about third-party query flow: on versions with the
   `search_web` fan-out (merged on `develop`, not in `v3.0.0`), the default
   `WEB_PROVIDERS=searxng,keenable,exa` sends every `search_web` query to the
   hosted services Keenable and Exa; `WEB_PROVIDERS=searxng` keeps `search_web`
   on SearXNG only (`docs/configuration.en.md`). No API key is read for them.
4. Before installing a downloaded release archive, verify its checksum and
   GitHub provenance attestation (`docs/deployment.en.md`, "Kubernetes and
   systemd"). Deploy immutable digests, never a mutable tag.
5. Change nothing outside three places: the repository clone, the deployment
   folder, and the skills folder of the agent you run in.
6. Never fix a problem by deleting volumes or state, and never weaken
   authentication: protected routes fail closed when `SOURCERUDDER_AUTH_KEY`
   is missing or wrong — that is by design.

## Prerequisites

Check each one and report what is missing; install nothing without asking.

- Docker Engine and Docker Compose v2 (`docker compose version`) for the
  Compose path; a Linux host with systemd for the systemd path.
- `curl` and `openssl`.
- Go 1.27.4+ only when building from source (`docs/development.en.md`).
- Outbound HTTPS to the search providers the deployment will use.
- For YouTube transcripts: the host pieces in `docs/deployment.en.md`, "YouTube
  transcripts" (yt-dlp venv, Node.js runtime, bgutil PO token server on
  loopback). Without them `fetch_youtube_transcript` returns
  `youtube_unavailable`; that is expected, not a failure.

## Install and deploy

Details and the commands to copy: `references/deploy.md`. Two supported paths:

- **Compose** (recommended): the root `compose.yaml` runs SourceRudder and a
  pinned SearXNG, both on loopback ports. Create `.env` from `.env.example`,
  set independent `SOURCERUDDER_AUTH_KEY` and `SEARXNG_SECRET` values without
  printing them, then `docker compose up --build -d`.
- **systemd**: install a verified release archive under `/opt/sourcerudder`
  with its `VERSION`, `IMAGE` and root-owned `BINARY_SHA256`, and secrets in
  `/etc/sourcerudder/sourcerudder.env`. The unit starts the binary on
  `127.0.0.1:8080` and refuses to start when the release set is inconsistent.

Kubernetes exists too (`deploy/kubernetes/deployment.yaml`, digest-pinned,
fails to start without its Secret and ConfigMap); treat it as an operator
task driven by `docs/deployment.en.md`.

## Connect an MCP client

Exact JSON for Claude Desktop, Cursor, OpenCode, Pi and VS Code:
`references/clients.md` and `docs/mcp-clients.en.md`. Two modes, never both for
one server entry:

- **Authenticated HTTP**: URL `http://127.0.0.1:8080/mcp` with
  `Authorization: Bearer $SOURCERUDDER_AUTH_KEY` (export the variable; never
  paste the value).
- **Local stdio**: an absolute path to the `sourcerudder` binary with
  `-transport stdio -searxng-url http://127.0.0.1:8888`. No HTTP credential
  applies because the client owns the process.

Restart or reload the client after changing configuration.

## Verify

Run on the machine that hosts the service; all loopback. Expected results come
from `docs/operations.en.md` and `docs/mcp-clients.en.md`.

```sh
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS -H "Authorization: Bearer ${SOURCERUDDER_AUTH_KEY}" \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"verify","version":"0"}}}' \
  http://127.0.0.1:8080/mcp
curl -fsS -H "Authorization: Bearer ${SOURCERUDDER_AUTH_KEY}" \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' \
  http://127.0.0.1:8080/mcp
curl -fsS -H "Authorization: Bearer ${SOURCERUDDER_AUTH_KEY}" \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"search_web","arguments":{"query":"golang context cancellation","maxResults":5,"format":"compact","detail":"titles"}}}' \
  http://127.0.0.1:8080/mcp
```

Success signals: `initialize` echoes a supported protocol version; `tools/list`
returns exactly 30 tools (the names are listed in `docs/mcp-clients.en.md`,
"Verify the wire contract"); the `search_web` call returns results with
`sourcesUsed` naming the providers that answered, and a skipped provider
appears in `warnings` without failing the call. A `401` means the credential
does not match; empty or `partial:true` results can mean provider degradation,
not an MCP failure. Report each check with its result, and which were not run.

## Upgrade and roll back

From `docs/deployment.en.md` ("Secrets and release safety") and
`docs/release/rollback.en.md`:

1. Before an upgrade, record the reviewed source revision and the immutable
   image digest (or the full systemd release set: binary, `BINARY_SHA256`,
   unit, `VERSION`, `IMAGE`). Keep them until the new version is proven.
2. Upgrade to a verified release: check `checksums.txt` and the GitHub
   attestation of each downloaded archive, then rebuild or restart.
3. Run the Verify section after every change.
4. Roll back by restoring the previous known-good revision or digest; for
   systemd, restore the whole release set together. Never roll back to a
   mutable tag. The in-memory cache and history are disposable; the optional
   local-index corpus and your secrets files are not — keep them.

## Troubleshooting

Known pitfalls and fixes: `references/troubleshooting.md`.
