<p align="center">
  <img src="docs/assets/brand/campaign/sourcerudder-hero-indigo.png" width="100%" alt="SourceRudder - Dirige cada búsqueda. Ve cada fuente.">
</p>

# SourceRudder

> **Ofrece a tus agentes de IA evidencia que puedan inspeccionar, no otra respuesta opaca.**

Un gateway de investigación autoalojado y nativo de MCP que reúne búsqueda,
recuperación segura, síntesis local, caché, historial y conocimiento curado por
el operador detrás de una interfaz estable.

[Documentación](docs/mcp-clients.es.md) · [Instalación](#úsalo-desde-un-agente) · [Arquitectura](docs/architecture.es.md) · [English](README.md) | [Español](README.es.md)

<p align="center">
  <a href="https://github.com/mdesantis1984/SourceRudder/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/mdesantis1984/SourceRudder/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="LICENSE"><img alt="Licencia MIT" src="https://img.shields.io/badge/licencia-MIT-334155"></a>
  <img alt="Docker Compose" src="https://img.shields.io/badge/docker--compose-2496ED?logo=docker&logoColor=white">
</p>
<p align="center">
  <a href="https://github.com/mdesantis1984/SourceRudder/releases/tag/v3.0.0"><img alt="Release 3.0.0" src="https://img.shields.io/badge/release-v3.0.0-455a64"></a>
  <img alt="Go 1.27.4" src="https://img.shields.io/badge/Go-1.27.4-455a64?logo=go&logoColor=white">
</p>
<p align="center">
  <img alt="30 herramientas MCP" src="https://img.shields.io/badge/herramientas_MCP-30-6a1b9a">
  <img alt="17 herramientas de búsqueda" src="https://img.shields.io/badge/búsquedas-17-6a1b9a">
</p>

Creado para desarrolladores que usan agentes de programación con MCP, copilotos
técnicos y automatización interna de investigación.

## Problema y diferenciador

Un único proveedor de respuestas delante de un agente controla todo el recorrido
de investigación: qué se busca, qué se recupera y qué evidencia llega a verse.
SourceRudder mantiene ese recorrido autoalojado e inspeccionable, para cualquier
flujo donde **el camino hasta la evidencia importe tanto como la respuesta**.

- **Evidencia, no veredictos.** Cada herramienta devuelve arrays estables,
  metadata de fuentes, strategy IDs, warnings, errores, estado de caché y
  resultados parciales explícitos, para que el agente decida si continúa,
  reintenta, degrada o se detiene ([superficie de investigación](docs/research-surface.es.md)).
- **Routing gobernable.** Routing autoalojado, HTTP autenticado, `stdio` local,
  recuperación acotada con controles SSRF, métricas observables y un corpus
  local inmutable opcional ([arquitectura](docs/architecture.es.md)).
- **Sin promesas de caja negra.** Las búsquedas externas contactan a los
  proveedores configurados; con el `WEB_PROVIDERS` por defecto, `search_web`
  también consulta los servicios de terceros Keenable y Exa. La síntesis local
  es determinista, no una llamada oculta a otro LLM
  ([límites](docs/research-surface.es.md#control-sin-promesas-de-caja-negra)).

### Por qué SourceRudder

| Lo que necesita tu agente | Lo que aporta SourceRudder |
|---|---|
| Más que una caja de búsqueda genérica | Herramientas específicas para código, paquetes, documentación oficial, academia, comunidades, medios, noticias, imágenes y web. |
| Evidencia que pueda procesar | Arrays estables, metadata de fuentes, strategy IDs, warnings, errores, estado de caché y resultados parciales explícitos. |
| Una capa de investigación gobernable | Routing autoalojado, HTTP autenticado, `stdio` local, recuperación acotada, métricas observables y un corpus local inmutable opcional. |

## Estado

El último tag publicado es `v3.0.0`. Cada estado se mantiene separado a propósito.

**Implementado** (código en esta rama):

- 30 herramientas MCP sobre `stdio` y HTTP autenticado: 17 herramientas de
  búsqueda específicas por fuente, fetch y extracción acotados, síntesis
  determinista y utilidades con estado ([superficie de investigación](docs/research-surface.es.md)).
- Fan-out de `search_web`: la query va en paralelo a SearXNG, Keenable y Exa y
  las respuestas se combinan, intercaladas y deduplicadas por URL canónica. La
  lista de proveedores es `WEB_PROVIDERS` / `-web-providers` (por defecto
  `searxng,keenable,exa`); no se lee ninguna API key. Un proveedor caído o con
  rate limit se saltea durante un cool-down y nunca hace fallar la llamada.
  Solo `search_web` hace fan-out; `search_doc_oficial` y el resto de las
  herramientas conservan su único backend ([configuración](docs/configuration.es.md)).
- Sets de resultados en el servidor con paginación por cursor y formatos de
  texto compactos para ahorrar tokens ([paginación](docs/research-surface.es.md#paginación-y-ahorro-de-tokens)).
- Corpus local inmutable opcional, métricas Prometheus y artefactos de
  despliegue para Docker Compose, Kubernetes y systemd ([despliegue](docs/deployment.es.md)).

**Verificado** (observado, con la evidencia en los documentos enlazados):

- 30 herramientas registradas y el recurso guía sobre `stdio` y HTTP
  autenticado, con strategy IDs estables ([superficie de investigación](docs/research-surface.es.md#disponible-hoy),
  [clientes MCP](docs/mcp-clients.es.md)).
- Medición antes/después del costo y la calidad de las respuestas de búsqueda
  sobre un corpus fijo ([medición](docs/quality/search-result-quality-measurement.md)).

**Publicado:**

- Release de GitHub `v3.0.0` con archivos públicos e imagen GHCR, con
  checksums, SBOM, procedencia y attestations. SourceRudder 2.0.0 fue el
  primer release público bajo este nombre ([changelog](CHANGELOG.es.md)).

**Planificado o sin publicar:**

- El fan-out de `search_web` descrito arriba está mergeado en `develop` y
  todavía no forma parte de ningún release publicado; `v3.0.0` consulta solo
  SearXNG.

## Prueba rápida

Requisitos: Go 1.27.4+, Docker y Docker Compose v2.

### Pruébalo localmente

```bash
git clone https://github.com/mdesantis1984/SourceRudder.git
cd SourceRudder
cp .env.example .env
# Configura valores independientes para SOURCERUDDER_AUTH_KEY y SEARXNG_SECRET.
docker compose up --build -d
curl -fsS http://127.0.0.1:8080/healthz
docker compose logs -f sourcerudder
```

Señal de éxito: `/healthz` responde, Compose muestra el servicio `sourcerudder`
en `127.0.0.1:${SOURCERUDDER_PORT:-8080}` y un `tools/list` de MCP a través de
[un cliente MCP](docs/mcp-clients.es.md) devuelve 30 herramientas. Para
detenerlo: `docker compose down`. Para compilar, probar o ejecutar sin Compose,
consulta la [guía de desarrollo](docs/development.es.md).

## Entorno QA local

```bash
export QA_AUTH_KEY="$(openssl rand -hex 32)"
make qa-build
make qa-up
make qa-smoke
make qa-down
```

El stack QA aislado publica sólo en loopback y permanece separado del proyecto
Compose de inicio rápido. El archivo opcional `.env.qa` es exclusivo de
desarrollo (solo-dev); nunca incluyas credenciales de producción.

## Flujo de arquitectura

### Recorrido de una solicitud

Un cliente MCP llama a una de las 30 herramientas; el routing elige el conector.
Solo `search_web` hace fan-out: SearXNG, Keenable y Exa reciben la query en
paralelo y la evidencia combinada y deduplicada vuelve con warnings por
proveedor. Un proveedor caído o con rate limit se saltea durante un cool-down y
nunca hace fallar la llamada. El texto de la query llega a esos servicios de
terceros salvo que el operador configure `WEB_PROVIDERS=searxng`. Detalle
completo: [arquitectura](docs/architecture.es.md).

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "ui-sans-serif, system-ui, sans-serif", "lineColor": "#6e7781", "textColor": "#1f2328", "edgeLabelBackground": "#ffffff"}}}%%
flowchart LR
    agent(["Agente de IA"]) -->|"MCP stdio / HTTP"| server["SourceRudder"]
    server --> route["Intención y routing de fuentes"]
    route -->|"search_web, paralelo"| sx["SearXNG"]
    route -->|"search_web, paralelo"| kn["Keenable"]
    route -->|"search_web, paralelo"| exa["Exa"]
    route --> direct["Proveedores directos"]
    route --> fetch["Fetch y extracción seguros"]
    route --> local[("Índice local")]
    sx --> ev["Evidencia estructurada"]
    kn -.->|"cool-down si falla"| ev
    exa --> ev
    direct --> ev
    fetch --> ev
    local --> ev
    ev --> agent

    subgraph fan ["fan-out de search_web"]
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

## Úsalo desde un agente

El repositorio incluye una skill portable, [`skill/sourcerudder`](skill/sourcerudder/SKILL.md),
que enseña a un agente de programación con IA a desplegar, conectar, verificar y
actualizar SourceRudder. Instálala una vez enlazándola en la carpeta de skills
de tu agente, desde la raíz del repositorio:

```bash
mkdir -p ~/.claude/skills && ln -s "$PWD/skill/sourcerudder" ~/.claude/skills/sourcerudder   # Claude Code
mkdir -p ~/.codex/skills  && ln -s "$PWD/skill/sourcerudder" ~/.codex/skills/sourcerudder    # Codex CLI
mkdir -p ~/.agents/skills && ln -s "$PWD/skill/sourcerudder" ~/.agents/skills/sourcerudder   # herramientas que leen ~/.agents/skills
```

Para cualquier otro agente, copia `skill/sourcerudder/SKILL.md` y la carpeta
`skill/sourcerudder/references/` al lugar donde ese agente carga skills o
instrucciones.

Luego dale al agente este único prompt:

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

## Capacidades y límites

| Capacidad | Evidencia | Límite |
|---|---|---|
| 30 herramientas MCP sobre `stdio` y HTTP autenticado | [Clientes MCP](docs/mcp-clients.es.md) | Expón HTTP solo mediante una red privada o un reverse proxy TLS ([Seguridad](SECURITY.es.md)). |
| 17 herramientas de búsqueda con sets de resultados en el servidor y paginación por cursor | [Superficie de investigación](docs/research-surface.es.md) | Un cursor solo sirve con la herramienta que lo emitió; los sets son por proceso, en memoria, con TTL de 15 minutos. |
| Fan-out de `search_web` a SearXNG, Keenable y Exa (`WEB_PROVIDERS`, por defecto `searxng,keenable,exa`; no se lee ninguna API key) | [Configuración](docs/configuration.es.md) | El texto de la query va a esos servicios de terceros salvo que el operador configure `WEB_PROVIDERS=searxng`. Un proveedor caído se saltea durante un cool-down. Mergeado en `develop`, sin publicar. |
| Recuperación acotada con controles SSRF en redirects y destinos resueltos | [Arquitectura](docs/architecture.es.md#límites-de-contrato-y-seguridad) | Solo URLs públicas; estados explícitos de bloqueo y degradación en lugar de reintentos silenciosos. |
| Índice local opcional de solo lectura | [Configuración](docs/configuration.es.md#backends-e-índice-local) | Un único corpus JSON validado; sin crawling ni fallback web. |
| Síntesis local determinista | [Superficie de investigación](docs/research-surface.es.md) | Solo agrupa, compara y resume; sin llamadas ocultas a otro LLM. |
| Métricas Prometheus, health endpoint y artefactos para Compose, Kubernetes y systemd | [Despliegue](docs/deployment.es.md), [Operaciones](docs/operations.es.md) | Los puertos publicados se atan a loopback; un proceso sano no demuestra que cada proveedor esté sano. |

## Explora el repositorio

Evalúalo con la [prueba rápida](#prueba-rápida), conéctalo con la
[guía de clientes MCP](docs/mcp-clients.es.md), opéralo empezando por el
[despliegue](docs/deployment.es.md) y extiéndelo mediante
[Contribuir](CONTRIBUTING.es.md) con un issue aprobado.

| Ruta | Qué hay |
|---|---|
| [`cmd/`](cmd/sourcerudder/) | Punto de entrada del binario: flags, transportes y wiring de servicios |
| [`internal/`](internal/) | Conectores (incluido el fan-out de `search_web`), servidor MCP, fetch, caché y planificación de búsqueda |
| [`pkg/`](pkg/types/) | Tipos Go públicos de solicitud y respuesta |
| [`skill/`](skill/sourcerudder/SKILL.md) | Skill portable para que un agente despliegue, conecte, verifique y actualice SourceRudder |
| [`docs/`](docs/architecture.es.md) | [Arquitectura](docs/architecture.es.md), [superficie de investigación](docs/research-surface.es.md), [configuración](docs/configuration.es.md), [despliegue](docs/deployment.es.md), [operaciones](docs/operations.es.md), [clientes MCP](docs/mcp-clients.es.md), [desarrollo](docs/development.es.md), [marca y reconocimiento a la comunidad](docs/brand.es.md), [calidad](docs/quality/search-result-quality-measurement.md), [legal](docs/legal/README.es.md) |
| [`deploy/`](deploy/) | Stack de calidad en Compose, Kubernetes, systemd y assets de transcripciones de YouTube |
| [`configs/`](configs/) | Configuración de ejemplo y corpus de ejemplo del índice local |
| [`scripts/`](scripts/) · [`tests/`](tests/) | Baseline de calidad, release gate, exportador de marca y checks de QA |
| [`MIGRATION-TO-2.0.md`](MIGRATION-TO-2.0.es.md) | Migración desde la línea histórica IA_Buscar |
| [`CONTRIBUTING.md`](CONTRIBUTING.es.md) | Flujo de desarrollo y tests |
| [`SECURITY.md`](SECURITY.es.md) · [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.es.md) · [`CHANGELOG.md`](CHANGELOG.es.md) · [`ACKNOWLEDGEMENTS.md`](ACKNOWLEDGEMENTS.es.md) | Políticas, historial y reconocimientos |

## Licencia y release

SourceRudder y la línea histórica IA_Buscar se distribuyen bajo la
[Licencia MIT](LICENSE) (copyright 2026 ThisCloud Services). MIT permite uso
comercial y no comercial, modificación, redistribución, sublicenciamiento y
venta, con la condición de conservar el aviso de copyright y el aviso de
permiso. El repositorio es público; `v3.0.0` es el último release de GitHub
publicado, y el fan-out de `search_web` en `develop` todavía no forma parte de
ningún release.

---

<p align="center"><strong>Dirige cada búsqueda. Ve cada fuente.</strong></p>
