# DevLens — Microservices Responsibility Matrix

| Service | Ownership | Owns data | API surface (conceptual) | Communicates with |
|---|---|---|---|---|---|
| **API Gateway** | Single entry point; request routing; validation; size limits; rate limit; correlation ids; consistent envelope | transient request context only | `POST /v1/repos`, `GET /v1/jobs/{id}`, `GET /v1/graphs/{jobId}`, `GET /v1/reports/{jobId}`, `GET /v1/ai/config` etc. | all services (proxy) |
| **Repository Service** | Validate/acquire source; GitHub public + local path; future private auth; temp storage; size/depth limits; path/symlink hardening; acquisition status | temp clone store (dedicated volume) | `POST /v1/sources` (acquire), `GET /v1/sources/{id}`, `DELETE /v1/sources/{id}` | GitHub/SCM; Orchestrator |
| **Analysis Orchestrator** | Orchestrate analysis lifecycle; job state; pipeline registry; full/selective; aggregate results; failure handling | job state (SQLite), pipeline registry | `POST /v1/jobs`, `GET /v1/jobs/{id}`, `GET /v1/jobs` | Repository, Code, Graph, Report, AI |
| **Code Analysis Service** | Discover files; detect languages/frameworks; parse via Tree-sitter adapters; extract classes/modules/imports/deps; detect API routes, DB/messaging; produce IR | analysis artifacts (parsed IR) | `POST /v1/analysis/discover`, `/languages`, `/parse`, `/infer` (idempotent bounded units) | Orchestrator |
| **Architecture Graph Service** | Consume IR; build component/dependency graphs; query/filter; provide graph data to UI | graph store (SQLite) | `GET /v1/graphs/{jobId}`, `GET /v1/graphs/{jobId}/nodes/{id}`, `GET /v1/components/{jobId}`, `GET /v1/relationships/{jobId}` | Orchestrator |
| **Report Service** | Generate JSON/Markdown reports; preserve source evidence; downloads | report store (SQLite + artifacts) | `POST /v1/reports`, `GET /v1/reports/{id}`, `GET /v1/reports/{id}/download` | Orchestrator, Graph |
| **AI Integration Service** (optional) | Provider abstraction (Anthropic/OpenAI-compat/Gemini/local); user-owned config; describe/interpret IR; label AI output | provider config (env/local file), session state | `POST /v1/ai/describe`, `GET /v1/ai/config` (user-scoped) | Anthropic/OpenAI/Gemini/local endpoints; Orchestrator |

## Responsibilities not owned by any service

- No service owns another's DB.
- No service executes repo code/scripts/Dockerfiles or runs package installs.
- No service embeds secrets; AI key lives only in user config and is never logged.

## Incoming/outgoing summarised

- **Orchestrator** is the only fan-out coordinator; services never call the orchestrator back.
- **Graph** and **Report** are read-centric consumers; they receive IR, they don't re-parse.
- **Gateway** is the only internet-facing surface; internal service-to-service traffic is private.
