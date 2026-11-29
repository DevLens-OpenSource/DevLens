# DevLens

DevLens is an open-source **Engineering Intelligence Toolkit** that helps developers understand their codebase, infrastructure, and production readiness.

- **RepoMap** — analyzes a GitHub repository (or a local path) and produces an interactive architecture map: components, dependencies, API endpoints, data/messaging integrations, and infrastructure.
- **InfraWise** — infrastructure intelligence: detects how an app is deployed, recommends suitable architectures, estimates cloud cost, and surfaces optimization opportunities.
- **ShipCheck** — production-readiness evaluation: security, reliability, testing/CI, deployment, and operations checks with a documented weighted score.
- **Unified Report** — one consolidated engineering report spanning all three modules, with transparent per-module status.

## Features

- **RepoMap analysis** — submit a GitHub URL, get a component/dependency/API/infra map.
- **Interactive graph** — React Flow visualization with search, filter, and node detail.
- **Unified engineering report** — overview, architecture, infrastructure, cost, security, reliability, testing, deployment, operations, and overall assessment.
- **InfraWise** — deterministic infrastructure recommendations, itemized cost estimates (versioned sample catalogs), and an evidence-based optimization center.
- **ShipCheck** — deterministic rule engine with PASS/FAIL/UNKNOWN statuses, dependency advisories, suppression, and export (JSON/Markdown/SARIF).
- **Standalone or full analysis** — run RepoMap, InfraWise, or ShipCheck alone, or all three together. InfraWise and ShipCheck run concurrently after RepoMap produces the IR.
- **BYOK AI (optional, disabled by default)** — bring your own provider key and model. Supported: OpenAI, Anthropic, Google Gemini, Azure OpenAI, Groq, any OpenAI-compatible endpoint, and local Ollama. Core analysis never depends on AI.
- **Microservices architecture** — 10 Go services behind an API gateway, with PostgreSQL persistence.
- **Security-first** — strict URL allowlist, path containment, size caps, secret redaction, AES-256-GCM encrypted secrets, key never exposed. Deterministic analysis is authoritative; AI output is labelled as generated.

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
        +----------------------+--------------------+---------------------+--------------+------------+
        |                      |                    |                     |              |            |
+-------v-------+  +-----------v----------+  +------v--------+  +------v-------+  +------v--------+  +------v--------+
|   repository   |  |   orchestrator      |  |    graph      |  |    report     |  |  infrawise   |  |  shipcheck   |
| acquire/scan   |  | job pipeline (PG)   |  | graph builder  |  | markdown/json |  | infra rec/cost |  | readiness rules |
+-------+--------+  +----------+----------+  +------+--------+  +------+-------+  +------+--------+  +------+--------+
        |                    |                    |                     |              |            |
+-------v---------------------v--------------------+---------------------v--------------v------------v-------+
|                           code analysis                                                       |  ai (optional) |
|  analyzers: Go AST, Java, Python (Flask/FastAPI), Node, deep infra YAML                 |  7 provider adapters|
+---------------------------------------------------+--------------------------------------+---------------+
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

## AI configuration (BYOK)

AI is **disabled by default** and is entirely optional. You bring your own provider key; DevLens never ships or pays for keys.

To configure AI, click the **AI disabled/enabled** indicator in the header (Settings → AI Providers). You can:

1. Select a provider.
2. Enter or select a model (manual entry always works; model discovery is available for OpenAI-compatible endpoints and Ollama).
3. Enter your API key (not required for local Ollama).
4. Configure the endpoint where applicable (Azure endpoint/deployment, OpenAI-compatible base URL, Ollama local address).
5. **Test the connection** before saving.
6. Save and set the default provider/model.

### Supported providers

| Provider | Key | Endpoint |
|---|---|---|
| OpenAI | Yes | `https://api.openai.com/v1` |
| Anthropic | Yes | `https://api.anthropic.com/v1` |
| Google Gemini | Yes | `https://generativelanguage.googleapis.com/v1beta` |
| Azure OpenAI | Yes | Endpoint + deployment + API version |
| Groq | Yes | `https://api.groq.com/openai/v1` |
| OpenAI-Compatible | Yes | Configurable base URL (e.g. vLLM, LM Studio) |
| Ollama (local) | No | `http://localhost:11434` (configurable) |

### Credential security

- API keys are encrypted at rest with **AES-256-GCM** under a `DEVLENS_SECRET_KEY`.
- **Zero configuration by default**: if you do not set `DEVLENS_SECRET_KEY`, DevLens generates a
  random 32-byte key on first boot and persists it in PostgreSQL (`ai_secrets`), so a fresh
  `docker compose up` works with no setup. Operators may opt in to a pinned key via `.env.ai`
  (copy `.env.example`).
- Keys are never logged, never returned by any API, never embedded in frontend source, and never sent to any provider other than the one you selected.
- In the UI, an existing key is masked and only shown as “configured”; you can rotate it by typing a new one.
- **Data sent**: when you explicitly request an AI summary, DevLens sends repository metadata (component names, dependency graph, resource inventory) to your configured provider. Source code is not sent. This is clearly disclosed in the UI before use.
- **AI is non-authoritative**: deterministic findings remain authoritative. AI output is labelled as generated and never alters severity scores or fabricates prices.

### Environment variables (defaults until runtime config overrides)

| Variable | Description |
|---|---|---|
| `DEVLENS_AI_ENABLED` | `true`/`false` (default `false`) |
| `DEVLENS_AI_PROVIDER` | `openai` \| `anthropic` \| `gemini` \| `azureopenai` \| `groq` \| `openai-compatible` \| `ollama` |
| `DEVLENS_AI_MODEL` | model name |
| `DEVLENS_AI_API_KEY` | API key (never committed) |
| `DEVLENS_AI_BASE_URL` | base URL for endpoint-configurable providers |
| `DEVLENS_AI_DEPLOYMENT` | Azure deployment name |
| `DEVLENS_AI_API_VERSION` | Azure API version |
| `DEVLENS_SECRET_KEY` | 32-byte hex AES master key for encrypting stored keys |

> **Encryption key setup**: by default a random key is auto-generated and persisted on first boot.
> To pin your own key, copy `.env.example` to `.env.ai` and set `DEVLENS_SECRET_KEY` to a
> 32-byte hex value (e.g. `openssl rand -hex 32`). Back it up; if lost, stored AI keys cannot
> be recovered (re-enter them). Rotate by re-entering keys after changing the value.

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

## ShipCheck quick reference

After any analysis, the header toggle switches to **ShipCheck** (enabled once a readiness report exists). It shows:

- **Overview** — overall readiness score, per-category PASS/FAIL/UNKNOWN counts, and critical/high blockers.
- **Security / Reliability / Testing & CI / Deployment / Operations** — evidence-based findings per category, each with severity, why it matters, and remediation.
- **Exports** — JSON, Markdown, or SARIF.
- **Suppression** — acknowledge a finding on a specific report.

ShipCheck is a deterministic rule engine. Missing evidence is reported as **UNKNOWN** and never counted as a pass.

## Roadmap

- **RepoMap** ✅ implemented
- **InfraWise** ✅ implemented
- **ShipCheck** ✅ implemented
- **Unified report + BYOK AI** ✅ implemented
- **Planned** — deeper language coverage, live-cost integration (opt-in), and self-hosted key rotation UX.

These reuse the versioned IR and service backbone; no architectural rework required.
