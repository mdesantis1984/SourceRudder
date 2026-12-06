# Deploy: commands

Source: `compose.yaml`, `docs/deployment.en.md`, `docs/configuration.en.md`,
`docs/development.en.md`. Run from the repository clone root unless stated.

## Compose (SourceRudder + SearXNG on loopback)

Create the environment file without printing the secrets. If `.env` already
exists, stop and ask: it may hold the credentials of a running deployment.

```sh
set -e
umask 077
[ ! -e .env ] || { echo ".env exists; not overwriting"; exit 1; }
grep -v '^SOURCERUDDER_AUTH_KEY=' .env.example | grep -v '^SEARXNG_SECRET=' > .env
{
  echo "SOURCERUDDER_AUTH_KEY=$(openssl rand -hex 32)"
  echo "SEARXNG_SECRET=$(openssl rand -hex 32)"
} >> .env
```

The two values must be independent secrets. Never echo the file. Then:

```sh
docker compose up --build -d
docker compose ps
curl -fsS http://127.0.0.1:8080/healthz
docker compose logs -f sourcerudder   # Ctrl-C to stop following
```

Ports: SourceRudder on `127.0.0.1:${SOURCERUDDER_PORT:-8080}`, SearXNG on
`127.0.0.1:${SEARXNG_PORT:-8888}`. Stop with `docker compose down` (never add
`--volumes` on a deployment that must keep state).

Compose stops with a message naming any required variable that is missing from
`.env`. Optional provider control (only on versions with the fan-out,
`v3.1.0` and later): add `WEB_PROVIDERS: searxng` under the `sourcerudder` service
`environment` in `compose.yaml` (the variable is not passed through by
default) to keep `search_web` queries off the hosted third-party providers
Keenable and Exa.

## systemd (release archive on a Linux host)

Verify the downloaded archive first, in the download folder:

```sh
sha256sum -c checksums.txt --ignore-missing
gh attestation verify sourcerudder_<version>_linux_<arch>.tar.gz \
  --repo mdesantis1984/SourceRudder
```

Install, as root, the matching release set as one atomic unit
(`docs/deployment.en.md`, "Kubernetes and systemd"): the binary under
`/opt/sourcerudder/bin/sourcerudder`, plus `/opt/sourcerudder/VERSION`,
`/opt/sourcerudder/IMAGE`, the root-owned
`/etc/sourcerudder/release/BINARY_SHA256`, and the rendered
`sourcerudder.service` unit shipped in the release. Secrets go in
`/etc/sourcerudder/sourcerudder.env`, owner-only, never printed:

```sh
umask 077
[ ! -e /etc/sourcerudder/sourcerudder.env ] || { echo "env file exists; not overwriting"; exit 1; }
install -d -m 0750 /etc/sourcerudder
printf 'SOURCERUDDER_AUTH_KEY=%s\nSEARXNG_URL=%s\n' \
  "$(openssl rand -hex 32)" "http://127.0.0.1:8888" \
  > /etc/sourcerudder/sourcerudder.env
```

```sh
systemctl daemon-reload
systemctl enable --now sourcerudder.service
systemctl status sourcerudder.service --no-pager
```

The unit starts on `127.0.0.1:8080` and verifies `VERSION`, `IMAGE` and
`BINARY_SHA256` before start; a mismatch is a refusal to start, not a bug.
SearXNG must be reachable at the URL the unit passes with `-searxng-url`
(`http://localhost:8888` in the shipped unit; the flag wins over `SEARXNG_URL`
in the env file). Run it with the Compose file or point the flag at an existing
instance. An operator-managed bridge may replace
the listen address with an explicit private IP; never an empty-host wildcard.

## Build from source (development only)

```sh
go build -o bin/sourcerudder ./cmd/sourcerudder
./bin/sourcerudder -transport stdio -searxng-url http://127.0.0.1:8888
```

For HTTP, export `SOURCERUDDER_AUTH_KEY` in the environment instead of passing
`-auth-key` (flags leak through process listings; `docs/configuration.en.md`).

## YouTube transcripts (optional host pieces)

Only when the user wants `fetch_youtube_transcript`: follow
`docs/deployment.en.md`, "YouTube transcripts" (`deploy/youtube/install-bgutil.sh`,
`deploy/youtube/install-ytdlp.sh`, the `yt-dlp-update.timer`, and the bgutil
server bound to `127.0.0.1:4416`). Never publish the bgutil port beyond
loopback: it is unauthenticated.
