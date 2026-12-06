package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// Resource models an MCP resource exposed through resources/list and
// resources/read. The MCP spec (2024-11-05) requires uri, name,
// mimeType, and a textual or binary blob; we only ship text resources
// for now, so the body lives in Text.
type Resource struct {
	URI         string
	Name        string
	Description string
	MimeType    string
	Text        string
}

// AgentGuideURI is the single static resource we expose today. It is
// stable: clients may cache it across requests. Do not rename the URI
// without an explicit version bump and changelog entry, since AI
// agents hardcode it into their tool catalogues.
const AgentGuideURI = "agent-guide://sourcerudder/wire-contract"

// agentGuideMIMEType is text/markdown so MCP clients can render it as
// documentation rather than trying to execute it.
const agentGuideMIMEType = "text/markdown"

// wireContractGuide is the static Spanish guide that teaches AI agents
// how to call SourceRudder's tools and how to read the responses. The
// content is intentionally hand-curated: every tool and field mentioned
// here must exist in this Server's registry today, or the behavioural
// tests in resources_test.go will fail.
//
// Source code, comments, and identifiers stay English; this single
// string is the only place where the guide is allowed to be Spanish,
// because the audience is the agent operator, not the codebase
// maintainer.
const wireContractGuide = `# Guía para agentes IA — Wire Contract de SourceRudder

Esta guía describe cómo invocar correctamente las 29 tools MCP registradas por SourceRudder
y cómo interpretar cada respuesta. Léela una vez antes de construir tu primer plan de búsqueda.

## 1. Cinco familias de tools

| Familia       | Tools                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Cuándo usarla |
|---------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------|
| Búsqueda      | search_web, search_news, search_doc_oficial, search_local_index, search_github, search_github_pr, search_github_issue, search_stackoverflow, search_npm, search_nuget, search_pypi, search_docker_hub, search_academic, search_reddit, search_youtube, search_images, search_tech_news                                                                                                                                                                                                                                                                                                                                  | Obtener una lista de SearchResultItem para responder a una pregunta. |
| Fetch/extract | fetch_url, fetch_and_extract, extract_structured, fetch_youtube_transcript                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Traer el contenido de una URL específica que ya conoces. |
| Validación    | validate_url, check_link_status                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Comprobar accesibilidad y seguridad (no SSRF) de una URL o lote de URLs. |
| Síntesis      | summarize_results, deep_research, compare_sources                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Resumir, organizar o comparar un array de SearchResultItem. |
| Tiempo        | get_current_date                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Obtener fecha/hora UTC consistente para citación. |

## 2. Familia de búsqueda — cuándo invocar cada tool

- search_web — fallback general. Consulta en paralelo SearxNG y los proveedores hosted sin API key habilitados (Keenable y Exa por defecto; flag -web-providers / env WEB_PROVIDERS) y combina los resultados: intercalados para que ningún proveedor llene solo el tope, deduplicados por URL canónica, con el proveedor de cada ítem en source. Es un fan-out, no una cadena de fallback: un proveedor caído, lento o con rate limit nunca falla la llamada; se saltea durante un cool-down (60 s o el Retry-After recibido) y se informa en warnings. Con los proveedores habilitados, el query sale de la LAN hacia esos servicios de terceros. Respeta language, timeRange, safeSearch (solo SearxNG los aplica). Mantiene strategy="searxng" cuando SearxNG contribuyó; sourcesUsed lista los proveedores que respondieron.
- search_news — artículos recientes. Resuelve con SearxNG (categoría news).
- search_doc_oficial — resolves Go and SearXNG through the bounded SourceRudder authoritative registry. Use filters.library to override query inference; filters.version is requested but not verified. Validated results use strategy="official_doc_registry_search". Unknown, ambiguous, failed, or unvalidated requests retain strategy="official_doc_web_fallback" and general web results.
- search_local_index — busca en un corpus JSON curado por el operador cuando LOCAL_INDEX_PATH está configurado y devuelve strategy="local_index_lexical". Sin corpus devuelve strategy="local_index_unavailable". Nunca recorre el filesystem, hace requests de red ni redirige a búsqueda web.
- search_github, search_github_pr, search_github_issue — endpoints de GitHub. search_github_pr y search_github_issue leen filters.state ("open" / "closed") para reducir el resultado.
- search_tech_news — noticias de tecnología e ingeniería de software: Hacker News (Algolia), Google News RSS y feeds RSS/Atom curados, sin clave.
- search_stackoverflow, search_npm, search_nuget, search_pypi, search_docker_hub, search_academic, search_youtube, search_images — conectores dedicados a un proveedor.
- search_reddit — posts públicos de Reddit indexados por el SearXNG local. Agrega la restricción site:reddit.com, acepta solo URLs de hilos públicos y devuelve strategy="searxng_reddit_index". Un fallo de SearXNG devuelve partial=true con warnings; un resultado 200 vacío es un resultado vacío real.

## 3. Input schema estable para tools de búsqueda

` + "```json" + `
{
  "query": "<string, requerido salvo que se envíe cursor>",
  "maxResults": <integer, tamaño de página: default 10 (20 en search_web), tope 100; con cursor se mantiene el de la primera página>,
  "cursor": "<string, nextCursor de una llamada anterior; sola basta, opcional>",
  "format": "<enum: 'json' (default) | 'compact'>",
  "detail": "<enum: 'titles' | 'snippets' (default) | 'full'; solo con format=compact>",
  "language": "<string BCP-47, ej: 'en', 'es'>",
  "safeSearch": <boolean, default true (moderado); false lo desactiva y deja pasar dominios adultos>,
  "timeRange": "<enum: '' | 'day' | 'week' | 'month' | 'year'>"
}
` + "```" + `

Sin query ni cursor la tool devuelve invalid_arguments: provide query or cursor. Se descartan los resultados sin host en la URL y, con safeSearch activo, los de dominios o títulos para adultos; la respuesta lo informa en warnings con la cantidad.

timeRange se reenvía a SearxNG; los conectores que no hablan SearxNG lo ignoran en silencio. No envíes valores fuera de ese enum; el servidor los aceptará pero el upstream los rechazará.

## 4. SearchResponse — campos estables

| Campo      | Tipo               | Significado |
|------------|--------------------|-------------|
| query      | string             | El query que recibió el server. |
| results    | SearchResultItem[] | SIEMPRE un array (nunca null, nunca ausente), aunque esté vacío. Cada elemento es SearchResultItem. |
| strategy   | string, opcional   | Backend concreto que respondió: "searxng", "searxng_reddit_index", "official_doc_registry_search", "official_doc_web_fallback", "local_index_lexical", "local_index_unavailable". En search_web se mantiene "searxng" cuando SearxNG contribuyó; "web_providers" indica que el operador quitó searxng de WEB_PROVIDERS y respondieron solo los proveedores hosted. Te dice si la tool habló con un proveedor real. |
| cached     | bool, opcional     | true si la respuesta vino del caché en proceso. |
| partial    | bool, opcional     | true cuando hubo degradación upstream (timeouts, 5xx, 429). Distingue "el upstream nos dio una respuesta incompleta" de "todo OK". |
| warnings   | string[], opcional | Lista de advertencias accionables (configuración, intent del planner, proveedores de search_web en cool-down, etc.). |
| errors     | string[], opcional | Lista de errores que impidieron recuperar datos. Se omite cuando está vacía. |
| resultSetId | string, opcional  | ID opaco (rs_ + 16 caracteres) de la copia completa de los resultados de esta búsqueda, guardada en el servidor unos 15 minutos. |
| total      | integer            | Cantidad de resultados guardados en el set (puede superar maxResults). |
| nextCursor | string, opcional   | Cursor opaco para la página siguiente. Solo aparece cuando quedan resultados. |

Paginación sin recortar: maxResults es el tamaño de página que elige quien llama, no un límite de lo que se obtiene. Para ver el resto, repite la tool con cursor = nextCursor (y el maxResults que prefieras): no hace ninguna petición de red. query sigue siendo requerido; si difiere de la original se añade un warning y se usa el set guardado. Un cursor mal formado devuelve invalid_cursor: <motivo>. Un set desconocido o vencido devuelve el error result_set_not_found: <id> (expired or unknown; run the search again); en ese caso vuelve a buscar.

Resultado de tools/call: structuredContent trae siempre la respuesta completa (objeto JSON); content trae un único bloque de texto. Con format=json (default) el texto es ese mismo JSON minificado. Con format=compact es texto de una línea por resultado (título | url | snippet), con detail=titles|snippets|full. Algunos clientes truncan el texto largo: para páginas grandes usa format=compact con detail=titles.

summary, keyFindings, sourcesUsed, confidence siguen presentes para compatibilidad pero NO son la fuente de verdad. La síntesis real se hace con las tools dedicadas de la familia 5.

### Cómo distinguir resultado vacío saludable vs degradado vs unconfigured

| Caso                                 | results | strategy                              | partial | errors | Notas |
|--------------------------------------|---------|---------------------------------------|----------|--------|-------|
| healthy empty (resultado vacío sano) | []      | "searxng", "searxng_reddit_index", "npm", etc.      | false    | []     | El upstream respondió 200 con cero items. No es degradación. |
| Índice local sin coincidencias       | []      | "local_index_lexical"                 | false    | []     | El corpus fue cargado pero no hubo coincidencias para todos los términos. |
| Upstream degradado (timeouts, 5xx)   | []      | nombre del conector                   | true     | [err]  | Hubo un error de transporte o HTTP >= 400 no recuperable. |
| Unconfigured (local_index)           | []      | "local_index_unavailable" | false    | [tag]  | La tool no habló con ningún proveedor real. |
| Fallback explícito (doc_oficial)     | [items] | "official_doc_web_fallback"           | false    | []     | Los resultados vienen del fallback web, no de docs oficiales. |

Regla práctica: si strategy empieza por "unavailable" o "unconfigured", la tool no habló con ningún proveedor real — no generes contenido a partir de sus resultados.

### SearchResultItem

` + "```json" + `
{
  "title": "<string>",
  "url": "<string>",
  "snippet": "<string>",
  "source": "<string, nombre del conector>",
  "type": "<string, ej: 'web', 'article'>",
  "score": <number, opcional>,
  "publishedAt": "<RFC3339 timestamp, opcional>",
  "author": "<string, opcional>",
  "tags": ["<string>"],
  "citationId": "<string, opcional>",
  "canonicalUrl": "<string, opcional>"
}
` + "```" + `

citationId se puede usar como clave estable entre invocaciones para resumir resultados o enlazar con un SearchResponse cacheado.

## 5. Familia de fetch/extract

fetch_url(url) — devuelve un FetchResponse (campos url, title, content, metadata, warnings) con extracción básica de title y metadata. Útil cuando quieres leer un documento en crudo.

fetch_and_extract(url, mode) — devuelve un FetchResponse con el contenido principal extraído según el modo. Modos aceptados: "auto" (default, intenta detectar el contenido principal), "article" (texto de un artículo), "documentation" (texto de una página de docs), "raw" (HTML sin extracción).

fetch_youtube_transcript(url, language?, maxChars?) — devuelve la transcripción de un video de YouTube (url, videoId, title, channel, uploadDate, duration, language, trackType manual|automatic, cached, truncated, totalChars, transcript) obtenida con yt-dlp y cacheada por video+idioma. url acepta URLs watch/youtu.be/shorts/embed/live o un ID de 11 caracteres; maxChars vale 60000 por defecto. fetch_url y fetch_and_extract delegan aquí las URLs de video (metadata.source="youtube_transcript") en vez de scrapear la página. Si falla con youtube_blocked (429 o bot check de YouTube), NO reintentes ni uses otras tools de fetch para ese video: espera unos minutos. Errores posibles: youtube_not_video, youtube_invalid_language, youtube_no_transcript, youtube_unavailable.

extract_structured(url) — devuelve un FetchResponse con tablas y metadata como un mapa JSON serializado en Content; ideal para páginas con datos tabulares.

Input schema estable:

` + "```json" + `
{
  "url": "<string, requerido, http(s) only>"
}
` + "```" + `

Para fetch_and_extract se agrega:

` + "```json" + `
"mode": "<enum: 'auto' | 'article' | 'documentation' | 'raw'>"
` + "```" + `

Notas: fetch_url y extract_structured IGNORAN mode. Los tres tools IGNORAN timeoutMs: el timeout de cada request es una decisión del server (boot-time --fetch-timeout-ms), no del cliente. La protección SSRF está activa — no se aceptan hosts "localhost", "*.local", IPs privadas (10/8, 172.16/12, 192.168/16, 127/8, 169.254/16, 0/8).

## 6. Familia de validación

validate_url(url) → ` + "`" + `{url, valid, error}` + "`" + `. valid=true si el HEAD devolvió < 400 y la URL pasó la protección SSRF. error contiene el motivo si valid=false.

check_link_status(urls) → ` + "`" + `[{url, valid, status, error}, ...]` + "`" + `. Rate limit interno: 200 ms entre requests. El orden de salida coincide con el orden de entrada.

## 7. Familia de síntesis

Las tres comparten el input schema:

` + "```json" + `
{
  "query": "<string, requerido>",
  "results": [SearchResultItem]
}
` + "```" + `

Nota: NO se aceptan ni se leen "style" ni "goal" en la versión actual — no los envíes, el server los descartará silenciosamente.

summarize_results(query, results) → ` + "`" + `{summary, keyFindings, citations, confidence}` + "`" + `. Cuando results=[], devuelve summary="No results to synthesize.", keyFindings=[], confidence=0.

deep_research(query, results) → ` + "`" + `{summary, themes[], keyFindings, comparison{}, confidence}` + "`" + `. Cada theme agrupa items por categoría heurística (Technical Documentation, Code & Programming, News & Updates, Packages & Dependencies, Community & Discussion, General).

compare_sources(query, results) → ` + "`" + `{sources[], consensus, divergences[]}` + "`" + `. sources[] incluye url, title, source, score, publishedAt, isMostRecent, snippetPreview.

## 8. Familia de tiempo

get_current_date() → ` + "`" + `{date, time, timezone, timestamp}` + "`" + `. date es YYYY-MM-DD, time es HH:MM:SS, timezone es siempre "UTC", timestamp es unix seconds. Úsala cuando cites "hoy" o necesites una fecha consistente entre tools.

## 9. Recursos para discoverability

agent-guide://sourcerudder/wire-contract (este documento) es accesible vía resources/read para que tu agente pueda releer la guía sin tener que memorizarla. Si tu MCP client soporta resources/list, lo verás anunciado automáticamente en initialize.

## 10. Errores que debes esperar

- "tool not found: <name>" — invocaste una tool que no existe. El server solo expone 29.
- "name is required" — falta el campo name en tools/call.
- "invalid args: <reason>" — el JSON de arguments no parsea contra el input schema. Revisa enums (timeRange, mode) y obligatorios (query, url, urls).

## 10b. Contrato de fetch (FetchResponse)

Los tools fetch, fetch_and_extract, extract_structured, validate_url y check_link_status comparten el mismo motor de fetch y exponen la misma FetchResponse con cuatro campos nuevos (a partir de 1.2.0):

- outcome — taxonomía fija de strings:
  - success — 2xx recibido.
  - blocked-target — DNS o texto detectó IP no pública / loopback / host interno. No se marca el dial.
  - blocked-redirect — un Location apuntaba a una IP no pública y fue rechazado.
  - too-many-redirects — la cadena excedió el cap (5 hops por defecto).
  - timeout — request lifecycle excedió el timeout configurado y no se reintentó.
  - transport-error — fallo TCP/TLS/DNS no clasificado como timeout.
  - http-error — status upstream no-2xx no retryable (404, 500 fuera de 502-504, etc.).
  - non-transient-failure — body/classification/argument errors.
  - transient-failure-retried-exhausted — se agotaron los reintentos sobre 429/502/503/504/timeout.
- status — código HTTP final, o 0 si nunca se recibió respuesta.
- redirectChain — lista de URLs seguidas, sin incluir el destino final.
- attempts — cantidad total de intentos (incluye reintentos). 1 = sin retry.

Configuración expuesta al operador:

- --fetch-timeout-ms (default 30000) — timeout del ciclo completo. También leíble vía env var FETCH_TIMEOUT_MS; el flag CLI gana cuando ambos están configurados.
- Variable de entorno FETCH_USER_AGENT (default: User-Agent de Chrome de escritorio; un valor explícito se respeta sin cambios).
- FETCH_MAX_REDIRECTS (default 5).
- FETCH_MAX_ATTEMPTS (default 3).
- Backoff: exponencial con jitter determinístico, base 200ms.

Política de retry: SOLO 429 y 502-504 más timeouts del transporte se reintentan. 4xx fuera de 429 NO se reintenta y se clasifica como http-error.

SSRF: el motor resuelve A/AAAA en cada hop (target inicial Y cada redirect), rechaza el hop si ALGUNA dirección cae en rango no público (loopback, RFC1918, link-local, CGNAT, multicast, reservados), y diala solo a la IP aprobada preservando el Host header y TLS ServerName. Rebinding entre validación y dial queda bloqueado porque la IP se fija en Transport.DialContext.

search_reddit no llama a la API de Reddit: consulta el SearXNG configurado para descubrir posts públicos ya indexados. La estrategia searxng_reddit_index identifica este backend.

## 11. Versionado

El contrato SearchResponse y los nombres de tools están congelados en esta rama. Cambios incompatibles requieren bump mayor del servidor y un changelog explícito en el README. Los IDs de estrategia ("searxng_reddit_index", "local_index_lexical", "local_index_unavailable", "official_doc_registry_search", "official_doc_web_fallback") también son estables — puedes hacer pattern matching sobre ellos.

## 12. Changelog

- **3.1.0** — search_web hace fan-out en paralelo a SearXNG y los proveedores hosted sin API key Keenable y Exa (` + "`" + `WEB_PROVIDERS` + "`" + `, por defecto ` + "`" + `searxng,keenable,exa` + "`" + `), combinando respuestas deduplicadas por URL canónica. El servidor registra 30 tools (se suman search_tech_news y fetch_youtube_transcript), la paginación usa ` + "`" + `cursor` + "`" + `/` + "`" + `nextCursor` + "`" + ` (los campos ` + "`" + `offset` + "`" + ` y ` + "`" + `resultSetId` + "`" + ` de las herramientas de búsqueda quedan retirados) y los errores de herramienta vuelven como resultado con ` + "`" + `isError: true` + "`" + ` en lugar del error JSON-RPC -32603. Los conectores e IDs de estrategia permanecen estables.
- **3.0.0** — se retira el forwarder opcional de observaciones publicado en 2.0.0; desaparecen sus flags, variables de entorno, configuración de despliegue y forwarding síncrono. Las 28 tools MCP, sus schemas, campos JSON, conectores e IDs de estrategia permanecen estables. El runtime incorpora además la corrección de métricas HTTP y latencia de búsqueda.
- **2.0.0** — el servidor adopta la identidad SourceRudder, el URI ` + "`" + `agent-guide://sourcerudder/wire-contract` + "`" + ` y el módulo ` + "`" + `github.com/mdesantis1984/SourceRudder` + "`" + `. Los nombres de tools, campos JSON, conectores e IDs de estrategia permanecen estables.
- **1.5.0** — search_local_index carga un corpus JSON local, explícito y read-only al iniciar; aplica ranking lexical determinista y devuelve ` + "`" + `local_index_lexical` + "`" + `. Sin LOCAL_INDEX_PATH conserva ` + "`" + `local_index_unavailable` + "`" + `. No hay crawling, requests de red ni manejo de credenciales.
- **1.4.0 unreleased feature candidate** — search_doc_oficial resolves Go and SearXNG through a bounded local registry, restricts SearXNG execution to approved documentation hosts, validates result provenance, and returns ` + "`" + `official_doc_registry_search` + "`" + `. Unknown, ambiguous, failed, or unvalidated requests retain the typed ` + "`" + `official_doc_web_fallback` + "`" + ` path. No tag, deployment, publication, or release was created.
- **1.3.2 unreleased bugfix candidate** — search_images retains a valid, distinct thumbnail_src as a labeled indexed preview alongside the selected image and source page when bounded context permits. This does not restore original-image access or change the SearchResponse schema, result URL, ranking, cache, or network behavior.
- **1.3.1 unreleased bugfix candidate** — search_images validates image URLs, preserves bounded upstream context, forwards SearXNG options, and ranks candidates using conservative whole-word lexical hints before applying maxResults; this does not infer semantic relevance. Partial warnings remain visible and the SearchResponse schema is unchanged. No tag, deployment, publication, or release was created.
- **1.3.0 release candidate** — search_reddit discovers public Reddit posts indexed by the configured SearXNG service and returns the stable ` + "`" + `searxng_reddit_index` + "`" + ` strategy. The SearchResponse schema is unchanged; deprecated Reddit user-agent and base-URL CLI options are no-ops retained for compatibility. This candidate has local Docker QA evidence only and is not deployed.
- **1.2.0** — Anonymous-only Reddit (sin OAuth, sin client_id/secret), release gate ejecutable con carve-out por nombre exacto de rama, fetch engine con outcomes explícitos (success / blocked-target / blocked-redirect / too-many-redirects / timeout / transport-error / http-error / non-transient-failure / transient-failure-retried-exhausted), degradación centralizada vía recordDegraded, cache key incluye TimeRange.
`

// buildResourcesRegistry returns the static MCP resources that
// resources/list advertises. Today there is exactly one: the agent
// guide. The list is intentionally small: agents should be able to
// read it without scanning noise.
func (s *Server) buildResourcesRegistry() {
	s.resourcesRegistry = []Resource{
		{
			URI:         AgentGuideURI,
			Name:        "sourcerudder-wire-contract",
			Description: "Guía en español para agentes IA: cuándo usar cada tool, cómo leer SearchResponse, cómo distinguir healthy empty de degradado y unconfigured, shapes de fetch/validación/síntesis/tiempo.",
			MimeType:    agentGuideMIMEType,
			Text:        wireContractGuide,
		},
	}
}

// HandleResourcesList is the JSON-RPC handler for resources/list.
// It is exposed for both the in-process and HTTP transports; tests
// exercise the HTTP path to prove end-to-end discoverability.
func (s *Server) HandleResourcesList(_ context.Context, _ json.RawMessage) (interface{}, error) {
	out := make([]map[string]interface{}, 0, len(s.resourcesRegistry))
	for _, r := range s.resourcesRegistry {
		out = append(out, map[string]interface{}{
			"uri":         r.URI,
			"name":        r.Name,
			"description": r.Description,
			"mimeType":    r.MimeType,
		})
	}
	return map[string]interface{}{"resources": out}, nil
}

// HandleResourcesRead is the JSON-RPC handler for resources/read.
// It looks up the resource by URI and returns its textual contents in
// the MCP standard envelope ({contents: [{uri, mimeType, text}]}).
// Unknown URIs return a JSON-RPC error with code -32002 (MCP reserves
// -32000 to -32099 for implementation-defined server errors); we use
// -32002 to match the convention other MCP servers adopt for
// "resource not found".
func (s *Server) HandleResourcesRead(_ context.Context, params json.RawMessage) (interface{}, error) {
	var req struct {
		URI string `json:"uri"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, fmt.Errorf("invalid params: %w", err)
	}
	if strings.TrimSpace(req.URI) == "" {
		return nil, fmt.Errorf("uri is required")
	}
	for _, r := range s.resourcesRegistry {
		if r.URI == req.URI {
			return map[string]interface{}{
				"contents": []map[string]interface{}{
					{
						"uri":      r.URI,
						"name":     r.Name,
						"mimeType": r.MimeType,
						"text":     r.Text,
					},
				},
			}, nil
		}
	}
	return nil, fmt.Errorf("resource not found: %s", req.URI)
}
