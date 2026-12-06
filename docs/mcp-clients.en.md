# MCP clients

[Español](mcp-clients.md) | [English](mcp-clients.en.md)

Connect each client to SourceRudder through either HTTP or `stdio`, not both for the same server entry. A successful connection exposes 30 tools and the guide resource `agent-guide://sourcerudder/wire-contract`.

## HTTP with Compose

Start the stack, then make `SOURCERUDDER_AUTH_KEY` available to the desktop client process:

```bash
export SOURCERUDDER_AUTH_KEY='<value-from-.env>'
```

The default MCP URL is `http://127.0.0.1:8080/mcp`.

### Cursor

Save in `.cursor/mcp.json` or `~/.cursor/mcp.json`:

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

### OpenCode

Add to `opencode.json`:

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "sourcerudder": {
      "type": "remote",
      "url": "http://127.0.0.1:8080/mcp",
      "oauth": false,
      "headers": { "Authorization": "Bearer {env:SOURCERUDDER_AUTH_KEY}" },
      "enabled": true
    }
  }
}
```

Verify with `opencode mcp list`.

### Pi

Save in `~/.pi/agent/mcp.json`:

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

Prefer native HTTP over stdio proxies such as `mcp-remote`. Use `codemode` so tools are callable from codemode scripts in the same turn, without waiting for `tool_search` to load them for a later model call. Verify with `pi mcp list` and run `/reload` in open sessions after changing configuration.

## Local stdio

Use an absolute path to `sourcerudder` and ensure SearXNG is reachable, commonly at `http://127.0.0.1:8888`. HTTP Bearer authentication does not apply because the client owns the process. With the default `WEB_PROVIDERS` (`searxng,keenable,exa`), `search_web` also queries the keyless hosted providers Keenable and Exa in parallel, so its query text goes to those third-party services; set `WEB_PROVIDERS=searxng` (or `-web-providers searxng`) to keep `search_web` on SearXNG only.

### Claude Desktop and Cursor

In `claude_desktop_config.json` or `.cursor/mcp.json`:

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

### Visual Studio Code

Save in `.vscode/mcp.json`:

```json
{
  "servers": {
    "sourcerudder": {
      "type": "stdio",
      "command": "/ABSOLUTE/PATH/sourcerudder",
      "args": ["-transport", "stdio", "-searxng-url", "http://127.0.0.1:8888"]
    }
  }
}
```

### OpenCode

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "sourcerudder": {
      "type": "local",
      "command": ["/ABSOLUTE/PATH/sourcerudder", "-transport", "stdio", "-searxng-url", "http://127.0.0.1:8888"],
      "enabled": true
    }
  }
}
```

### Pi

Save in `~/.pi/agent/mcp.json`:

```json
{
  "mcpServers": {
    "sourcerudder": {
      "command": "/ABSOLUTE/PATH/sourcerudder",
      "args": ["-transport", "stdio", "-searxng-url", "http://127.0.0.1:8888"],
      "exposure": "codemode"
    }
  }
}
```

## Verify the wire contract

`initialize` echoes a supported requested protocol version (`2025-11-25`, `2025-06-18`, or `2024-11-05`), otherwise returning `2025-11-25`. Version `2025-03-26` is not advertised because it requires receiving JSON-RPC batches. HTTP GET/POST requests with an unsupported `MCP-Protocol-Version` header receive `400`.

Restart the client after changing configuration. For HTTP, use the following JSON-RPC request:

```bash
curl -fsS \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer ${SOURCERUDDER_AUTH_KEY}" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}' \
  http://127.0.0.1:8080/mcp
```

The 30 tool names are `search_web`, `search_news`, `search_doc_oficial`, `search_local_index`, `search_github`, `search_github_pr`, `search_github_issue`, `search_stackoverflow`, `search_npm`, `search_nuget`, `search_pypi`, `search_docker_hub`, `search_academic`, `search_reddit`, `search_youtube`, `search_images`, `search_tech_news`, `fetch_url`, `fetch_and_extract`, `fetch_youtube_transcript`, `extract_structured`, `validate_url`, `check_link_status`, `summarize_results`, `deep_research`, `compare_sources`, `get_cached`, `invalidate_cache`, `get_search_history`, and `get_current_date`.

`fetch_url` and `fetch_and_extract` delegate YouTube video URLs to `fetch_youtube_transcript` instead of scraping the watch page; channels, searches, and other URLs are fetched as before. `fetch_youtube_transcript` takes `url`, optional `language`, and optional `maxChars` (default 60000, maximum 400000). A `youtube_blocked` error means YouTube blocked the server IP: do not retry and do not try other fetch tools for that video.

Each `tools/list` entry also carries `title` and `annotations`, and the search and synthesis tools an `outputSchema` that their `structuredContent` conforms to. A failed call returns `isError: true` with an actionable text message instead of a JSON-RPC error; JSON-RPC errors are reserved for unknown tools and malformed requests. Details are in [configuration](configuration.en.md). In Pi, `exposure: "codemode"` scripts receive `structuredContent` typed from the `outputSchema`, so filter it in the script and return only what the model needs.

Keep the returned JSON shape, connector names, and strategy IDs intact. In particular, `search_doc_oficial` returns `official_doc_registry_search` or `official_doc_web_fallback`; the optional local index returns `local_index_lexical` or `local_index_unavailable`; and Reddit uses `searxng_reddit_index`. A `401` means the HTTP credential does not match. Empty or `partial:true` search results can indicate provider degradation rather than an MCP connection failure.

## Client references

- [Cursor MCP](https://cursor.com/docs/mcp)
- [OpenCode MCP servers](https://opencode.ai/docs/mcp-servers/)
- [Pi MCP servers](https://pi.dev/docs/mcp)
- [Visual Studio Code MCP configuration](https://code.visualstudio.com/docs/agents/reference/mcp-configuration)
- [Claude Desktop local MCP servers](https://support.claude.com/en/articles/10949351-getting-started-with-local-mcp-servers-on-claude-desktop)
