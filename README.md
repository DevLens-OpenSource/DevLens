# DevLens

DevLens is an open-source, microservices-based codebase visualization platform.

- **Part 1 — RepoMap**: analyzes a GitHub repository (or local path) and produces an interactive architecture visualization: components, dependencies, API endpoints, data/messaging integrations, and infrastructure.
- **Part 2 — InfraWise**: infrastructure intelligence — detects how an app is deployed, recommends suitable architectures, estimates cloud cost, and surfaces optimization opportunities.

## Features

- **RepoMap analysis** — submit a GitHub URL, get a component/dependency/API/infra map.
- **Interactive graph** — React Flow visualization with search, filter, and node detail (incoming/outgoing edges).
- **Multi-view frontend** — Overview, Graph, Components, API, and Data views with report download.
- **InfraWise** — infrastructure overview, deterministic architecture recommendations, itemized cost estimates (AWS/Azure/GCP sample catalogs), and evidence-based optimization center.
- **AI enhancement (optional, disabled by default)** — provider-independent (OpenAI, Anthropic, Gemini, local/compatible). Users bring their own key; core analysis never depends on AI.
- **Microservices architecture** — 9 Go services behind an API gateway, with PostgreSQL persistence.
- **Security-first** — strict URL allowlist, path containment, size caps, secret redaction, key never exposed or logged; InfraWise is read-only.

## Architecture

```
                       +----------------+
                       |   frontend     |  React + TS + Vite + React Flow
                       +-------+--------+
                               | /api/v1
                       +-------v--------+
                       |  API Gateway   |  reverse proxy, rate limit, CORS, correlation IDs
                       +-------+--------+
                               |
        +----------------------+--------------------+---------------------+--------------+
        |                      |                    |                     |              |
+-------v-------+  +-----------v----------+  +------v--------+  +------v-------+  +------v--------+
|   repository   |  |   orchestrator      |  |    graph      |  |    report     |  |  infrawise   |
| acquire/scan   |  | job pipeline (PG)   |  | graph builder  |  | markdown/json |  | infra rec/cost |
+-------+--------+  +----------+----------+  +------+--------+  +------+-------+  +------+--------+
        |                    |                    |                     |              |
+-------v---------------------v--------------------+---------------------v--------------v-------+
|                           code analysis                                           |  ai (optional) |
|  analyzers: Go AST, Java, Python (Flask/FastAPI), Node, deep infra YAML        |  provider adapters|
+---------------------------------------------------+------------------------------+---------------+
```

## Quick start

Prerequisites: Docker + Docker Compose.

```bash
git clone https://github.com/devlens/devlens.git
cd devlens
docker compose up --build
```

- Frontend: http://localhost:5173
- API gateway: http://localhost:8080/api/v1
- Postgres: `localhost:5432` (db `devlens`, user `devlens`, password `devlens_local_dev`)

Submit a GitHub URL in the UI and follow the job progress. Once completed, explore the graph and download the report.

## AI configuration

AI is **disabled by default**. To enable it, click the AI status indicator in the header and configure:

- Provider: `openai`, `anthropic`, `gemini`, `local` (OpenAI-compatible, e.g. Ollama).
- Model: provider-specific (e.g. `gpt-4o`, `claude-sonnet-4-5`, `gemini-1.5-pro`).
- API key: your own. It is stored server-side in PostgreSQL, never logged, and never returned by any API.

Alternatively, set environment variables for the AI service (used as defaults until runtime config overrides):

| Variable | Description |
|---|---|---|
| `DEVLENS_AI_ENABLED` | `true`/`false` (default `false`) |
| `DEVLENS_AI_PROVIDER` | one of `openai`, `anthropic`, `gemini`, `local` |
| `DEVLENS_AI_MODEL` | model name |
| `DEVLENS_AI_API_KEY` | API key (never committed) |

## Development

- Go 1.23+, Node 20+.
- Services live in `services/` (each a Go module); frontend in `frontend/`.
- Run Go tests: `go test ./services/...` (or inside the dev container).
- Frontend typecheck/build: `cd frontend && npx tsc --noEmit && npm run build`.

## Documentation

- Architecture / design: `docs/architecture/`
- OpenAPI specs: `docs/openapi/`

## Security model

- Only `https://` sources from allowlisted hosts (`github.com`, `gitlab.com`, `bitbucket.org`).
- Repository code is **never executed**; only parsed/analyzed.
- File reads are contained to the clone root (path-traversal / symlink-escape blocked).
- Strict size caps on files, manifests, and request bodies.
- Secrets are redacted from logs via pattern + entropy detection.
- AI keys never appear in logs, frontend source, reports, or commits.

## InfraWise quick reference

After any analysis, the header toggle switches to **InfraWise** (enabled once an infra report exists). It shows:

- **Overview** — detected resource inventory, kind/provider distribution, warnings, and per-resource detail with source evidence.
- **Recommendations** — deterministic architecture alternatives (VM / managed container / serverless / Kubernetes, where justified) with suitability, pros/cons, and trade-offs.
- **Cost** — itemized monthly estimates with fixed vs usage split, provider/region, and an explicit disclaimer. Pricing uses **versioned sample catalogs** (clearly labeled, not live invoices); no cloud credentials are required.
- **Optimizations** — prioritized, evidence-based cost/architecture improvements.

InfraWise is **read-only**: it analyzes and recommends, never provisions. AI, when enabled, only adds labeled interpretations; it is never a source of truth for detection or pricing.

## Roadmap

- **Part 2 — InfraWise** ✅ implemented (infra detection, recommendations, cost estimation, optimization).
- **Part 3 — ShipCheck**: release-readiness checks (future).

These reuse the versioned IR and service backbone; no architectural rework required.
