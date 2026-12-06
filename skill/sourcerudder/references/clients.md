# Connect MCP clients

Source: `docs/mcp-clients.en.md` (it has every tested configuration; this file is
the short path). Use HTTP or `stdio` for one server entry, never both. Export
`SOURCERUDDER_AUTH_KEY` to the client process for HTTP; never paste the value.

## Authenticated HTTP (Compose or systemd deployment)

Default URL: `http://127.0.0.1:8080/mcp`.

Cursor (`.cursor/mcp.json` or `~/.cursor/mcp.json`):

```json
{
  "mcpServers": {
    "sourcerudder": {
      "url": "http://127.0.0.1:8080/mcp",
      "headers": { "Authorization": "Bearer ${env:SOURCERUDDER_AUTH_KEY}" }
    }
  }
}
```

Pi (`~/.pi/agent/mcp.json`; `exposure: "codemode"` recommended):

```json
{
  "mcpServers": {
    "sourcerudder": {
      "url": "http://127.0.0.1:8080/mcp",
      "headers": { "Authorization": "Bearer ${SOURCERUDDER_AUTH_KEY}" },
      "exposure": "codemode",
      "timeout": 120
    }
  }
}
```

OpenCode (`opencode.json`): `"type": "remote"`, the same URL and header, and
`"oauth": false`; verify with `opencode mcp list`. Prefer native HTTP over
stdio proxies such as `mcp-remote`.

## Local stdio (client owns the process)

Claude Desktop (`claude_desktop_config.json`), Cursor, VS Code
(`.vscode/mcp.json`, `"type": "stdio"`), OpenCode (`"type": "local"`) and Pi
all take the same command:

```json
{
  "mcpServers": {
    "sourcerudder": {
      "command": "/ABSOLUTE/PATH/sourcerudder",
      "args": ["-transport", "stdio", "-searxng-url", "http://127.0.0.1:8888"]
    }
  }
}
```

SearXNG must be reachable at that URL. On versions with the `search_web`
fan-out (`v3.1.0` and later), the default `WEB_PROVIDERS` also sends `search_web`
queries to the hosted providers Keenable and Exa; set the environment variable
`WEB_PROVIDERS=searxng` for the server process (most clients accept an `env`
object in the server entry, or add `-web-providers searxng` to `args`) to keep
`search_web` on SearXNG only.

## After connecting

Restart the client (Pi: `/reload`), list the tools (expect 30 plus the
resource `agent-guide://sourcerudder/wire-contract`), and run one `search_web`
call. Inspect `strategy`, `partial`, `warnings` and `errors` before treating an
empty result as a connection failure.
