[English](research-surface.md) | [Español](research-surface.es.md)

# Superficie de investigación

El recurso MCP `agent-guide://sourcerudder/wire-contract` documenta el contrato
estable mediante `resources/list` y `resources/read`. Las respuestas de búsqueda
mantienen arrays JSON para `results`, `sourcesUsed`, `warnings` y `errors`;
`results` nunca es `null`.

## Grupos de herramientas

| Grupo | Herramientas |
|---|---|
| Búsqueda | `search_web`, `search_news`, `search_doc_oficial`, `search_local_index`, `search_github`, `search_github_pr`, `search_github_issue`, `search_stackoverflow`, `search_npm`, `search_nuget`, `search_pypi`, `search_docker_hub`, `search_academic`, `search_reddit`, `search_youtube`, `search_images`, `search_tech_news` |
| Recuperación y validación | `fetch_url`, `fetch_and_extract`, `fetch_youtube_transcript`, `extract_structured`, `validate_url`, `check_link_status` |
| Síntesis | `summarize_results`, `deep_research`, `compare_sources` |
| Utilidades con estado | `get_cached`, `invalidate_cache`, `get_search_history`, `get_current_date` |

## Disponible hoy

| Superficie | Estado verificado |
|---|---|
| Servidor MCP | 30 herramientas registradas sobre `stdio` y HTTP autenticado. |
| Búsqueda | 17 herramientas específicas con tamaño de página elegido por quien llama y paginación por cursor. |
| Recuperación | Validación de URL, controles de redirects/DNS, extracción, reintentos y estados explícitos de bloqueo o fallo. |
| Investigación local | Corpus JSON inmutable y curado por el operador, sin crawling ni fallback de red. |
| Operaciones | Métricas Prometheus, health endpoint, Docker Compose, Kubernetes y systemd. |
| Distribución | Archivos públicos 3.0.0 e imagen GHCR con checksums, SBOM, procedencia y attestations. |

Los conectores incluyen SearXNG, los proveedores web hosted sin API key
Keenable y Exa (el fan-out de `search_web`; vea la
[arquitectura](architecture.es.md)), GitHub, Stack Overflow, npm, NuGet, PyPI,
Docker Hub y el registro de documentación oficial. Los strategy IDs permanecen
estables, incluidos `official_doc_registry_search`,
`official_doc_web_fallback`, `local_index_lexical` y
`local_index_unavailable`.

## Paginación y ahorro de tokens

Cada búsqueda guarda su set completo de resultados en el servidor y devuelve una
página con `resultSetId`, `total` y, mientras quedan resultados, un `nextCursor`
opaco. Envíalo como `cursor` para leer la página siguiente sin otra petición al
proveedor (un cursor solo sirve con la herramienta que lo emitió). Elige
`format=compact` con `detail=titles`, `snippets` o `full` para recibir una línea
`title | url | snippet` por resultado en lugar de JSON; `structuredContent`
siempre trae la respuesta completa. Las llamadas fallidas devuelven
`isError: true` con un mensaje legible.

```json
{"name": "search_web", "arguments": {"query": "golang context cancellation", "maxResults": 20, "format": "compact", "detail": "titles"}}
{"name": "search_web", "arguments": {"query": "golang context cancellation", "cursor": "<nextCursor>", "format": "compact"}}
```

Consulta [Configuración](configuration.es.md#sets-de-resultados-y-paginación) y la
[medición antes/después](quality/search-result-quality-measurement.md).

## Control sin promesas de caja negra

- Las búsquedas externas contactan a los proveedores configurados; autoalojado
  no significa que cada request permanezca dentro de tu red. Con el
  `WEB_PROVIDERS` por defecto (`searxng,keenable,exa`), cada query de
  `search_web` también se envía a los servicios de terceros Keenable y Exa;
  configura `WEB_PROVIDERS=searxng` para que `search_web` use solo SearXNG.
- La síntesis local agrupa, compara y resume de forma determinista; no realiza
  una llamada oculta a otro LLM.
- El índice local lee un único corpus validado y nunca recorre tu filesystem.
- La recuperación valida redirects y destinos resueltos para reducir exposición
  a SSRF y conserva estados explícitos de bloqueo y degradación.
