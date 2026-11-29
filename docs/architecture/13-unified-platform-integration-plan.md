# Phase 0 — Unified Platform Integration Plan

> Status: Discovery complete. This document records the actual repository state
> (as inspected) and the prioritized plan. It is the source of truth for all
> subsequent phases.

## 1. Current Architecture

DevLens is a microservices platform of **11 Go services** behind a reverse-proxy
gateway, with a React + TypeScript + Vite frontend and PostgreSQL persistence.

| Service | Port | Responsibility |
|---|---|---|
| gateway | 8080 | Reverse proxy, per-IP rate limit, CORS, correlation IDs |
| repository | 8081 | Safe clone of GitHub/GitLab/Bitbucket or local path; file serving |
| orchestrator | 8082 | Job state machine + pipeline across services |
| codeanalysis | 8083 | RepoMap analyzers (Go AST, Java, Python, Node, infra YAML/TF) |
| graph | 8084 | Graph builder + persistence |
| report | 8085 | Markdown/JSON report generation |
| ai | 8086 | Optional BYOK provider adapters (openai/anthropic/gemini/local) + settings |
| infrawise | 8087 | Infra detection/recommendations/cost/optimizations (deterministic) |
| shipcheck | 8088 | Production-readiness rules engine (security/reliability/testing/deployment/operations) |

**Shared backbone:** `services/shared` provides IR (schema `1.1.0`), DB,
crypto (AES-256-GCM), errors, HTTP envelope/health, logging, redaction.
`go.work` wires all modules.

**Frontend:** single-page app, `App.tsx` with three modes (RepoMap / InfraWise /
ShipCheck), a left analysis sidebar, per-module tab views, and an AI settings
modal. Vite dev server + Nginx container.

## 2. Existing Working Functionality (verified)

- **Builds:** every Go service builds cleanly (`go build ./...` passes on all 11).
- **Frontend:** typecheck passes (`tsc --noEmit`), **13 Vitest tests pass**,
  production build succeeds (399.6 kB JS / 42.3 kB CSS).
- **Go tests:** `shared/ir`, `shared/redact`, `repository`, `codeanalysis`,
  `codeanalysis/analyzers`, `orchestrator`, `ai`, `infrawise/pricing`,
  `infrawise/recommend`, `shipcheck/deps`, `shipcheck/rules` all **pass**.
- **Restore path (git 3cef894):** completed jobs re-fetch live data so a
  reloaded job shows reports.
- **Pipeline:** acquire → discover (RepoMap) → graph → report → infrawise →
  shipcheck. InfraWise and ShipCheck are already **non-fatal** (a failure there
  does not fail the job) — partial results are preserved.
- **InfraWise:** deterministic resources, recommendations, versioned sample cost
  catalogs (AWS/Azure/GCP), optimizations. Read-only.
- **ShipCheck:** plugin rule registry, weighted category assessment (UNKNOWN
  never improves score), dependency advisor, suppressions, export (JSON/MD/SARIF),
  standalone CLI.
- **Security fundamentals (verified in code):**
  - URL allowlist: `https://` + github.com/gitlab.com/bitbucket.org only.
  - Clone dir containment: `isWithinRoot` + clean path + symlink-escape block.
  - File reads capped (`io.LimitReader`), path traversal rejected.
  - AI keys encrypted at rest (AES-256-GCM) and never returned by APIs.
  - Redaction package covers logs.

## 3. Incomplete Functionality

- **Unified report:** there is no consolidated engineering report across modules;
  the frontend shows separate tabs per module.
- **Concurrent execution:** InfraWise and ShipCheck run sequentially even though
  they are independent given the IR (per-phase requirement: run concurrent).
- **Standalone module runs:** orchestrator always runs the full pipeline; no
  “RepoMap only / InfraWise only / ShipCheck only” mode.
- **Module-level status granularity:** job steps exist, but the UI/backend don't
  expose an explicit per-module completed/failed/skipped result set.
- **BYOK provider coverage:** only OpenAI, Anthropic, Gemini, and a fixed
  `local` (Ollama at `localhost:11434`). Missing: Azure OpenAI, Groq,
  OpenAI-Compatible with configurable base URL, and Ollama as a named provider.
- **AI connection test:** not exposed in UI or API.
- **Model discovery:** none; models are always typed manually.
- **Per-module AI explanations:** only a generic `/ai/describe` endpoint; the
  RepoMap / InfraWise / ShipCheck UIs do not surface AI interpretations.
- **Docs/roadmap stale:** README lists ShipCheck as “future/roadmap” although it
  is implemented.

## 4. Integration Problems

1. **Gateway contract test breaks in CI (confirmed).** `TestGatewayContract`
   proxies to `http://orchestrator:8082` and `http://ai:8086`, which are not
   reachable during `go test`. `GET /api/v1/jobs` and `GET /api/v1/ai/status`
   therefore return 500. This fails the `go-unit` CI job on every run.
   **Fix:** make the contract test assert routing with a stub upstream (or only
   run it against a live compose stack), not live container hostnames.
2. **Environment-dependent Go test failures (not a code bug):** `shared/crypto`,
   `graph`, `report` fail to *execute* tests because the host OS “Application
   Control policy” blocks the temporary test binaries. This is a Windows
   environment restriction, not a repository defect. In CI (Linux) these run.
   Affected: `crypto`, `graph`, `report` test binaries.
3. **No module isolation in the job view:** if InfraWise or ShipCheck fail, the
   frontend only shows a text detail on the step; there is no explicit
   “skipped vs failed vs completed” module health indicator.
4. **`.env.ai` ships a real-looking key** (`DEVLENS_SECRET_KEY`) in the working
   tree. It is gitignored (safe from history) and used as the AES master key.
   It must be treated as a **deployment secret**, generated per install, not
   checked in as a default.

## 5. Architectural Inconsistencies

- README architecture diagram omits ShipCheck and the AI service's per-provider
  adapters.
- README says “9 Go services”; there are 10 backend services + gateway = 11.
- The AI `local` provider is conflated with “OpenAI-compatible”; the prompt
  requires a distinct, configurable OpenAI-Compatible adapter with its own base
  URL, plus Ollama as a first-class provider.
- Frontend `types.ts` and backend IR definitions are hand-synchronized (no
  shared codegen); acceptable but must be kept in lockstep.

## 6. Potential Breaking Changes

- Adding providers to `providers` map and `providersList()` is **additive** and
  backward-compatible (existing keys unchanged).
- Changing the job result to include module status is **additive** (new fields).
- Making InfraWise/ShipCheck steps concurrent is behaviorally transparent (same
  outputs, different timing).
- Adding a unified report endpoint is additive; the existing per-module report
  endpoints stay.
- **Backward-compatible IR:** `ir.Envelope` must keep `1.1.0`; any new fields
  are omitempty-additive. No existing IR consumers will break.

## 7. BYOK Implementation Strategy

1. **Provider interface** stays `Complete(ctx, model, prompt)`.
2. **Add adapters:**
   - `azureopenai` — Azure endpoint + `api-version` + deployment name.
   - `groq` — Groq API (`https://api.groq.com/openai/v1`, OpenAI-compatible).
   - `openai-compatible` — configurable base URL + optional key.
   - `ollama` — local `http://localhost:11434/api/chat` without a key.
3. **Registry** gains metadata: whether a provider requires a key, supports model
   discovery, and its default base URL. UI uses this to adapt.
4. **Connection test:** new `POST /api/v1/ai/test` that issues a tiny completion
   and returns a friendly error on failure (invalid key / wrong endpoint / bad
   model / timeout / provider down).
5. **Model selection:** manual entry always available; model discovery where the
   provider exposes it (Ollama `/api/tags`, OpenAI-compatible `/models`);
   otherwise the UI explains manual entry.
6. **Security:** keys remain encrypted with AES-256-GCM under
   `DEVLENS_SECRET_KEY`. No plaintext persistence. No logging of keys. The UI
   masks stored keys (never echoes them back — only a “configured” indicator).
7. **AI stays optional:** deterministic analysis never requires a provider.
   Provider failures are surfaced as labelled, non-authoritative “AI unavailable”
   and never block or alter deterministic findings.

## 8. Testing & Verification Strategy

- `go build ./...` on all services; `go vet ./...`; `go test ./...`.
- Frontend: `tsc --noEmit`, `vitest run`, `npm run build`.
- Fix the gateway contract test to use stub upstreams so `go test` passes
  without a live compose stack.
- Add unit tests for the new provider adapters (request shape, auth header,
  error mapping) using `httptest` servers — no live credentials required.
- Add an orchestrator test for concurrent infra/ship scheduling and module-status
  results.
- Run the compose E2E script if Docker is available in this environment.
- Report anything not verifiable in this environment as NOT VERIFIED.

## 9. Prioritized Implementation Plan

### P0 — Fix CI/blocking issues
- [ ] Fix gateway contract test (stub upstreams) so `go test ./services/gateway`
      passes standalone.

### P1 — Unified pipeline (Phase 1)
- [ ] Run InfraWise + ShipCheck concurrently after RepoMap completes.
- [ ] Add per-module status (completed/failed/skipped) to job result.
- [ ] Add “analyze mode” to job creation: `full | repomap | infrawise |
      shipcheck` (standalone module runs).
- [ ] Surface module status + standalone mode in the frontend.

### P2 — BYOK (Phase 2)
- [ ] Add Azure OpenAI, Groq, OpenAI-Compatible (base URL), Ollama adapters.
- [ ] Add provider metadata registry (requires-key, supports-discovery, base URL).
- [ ] Add `POST /api/v1/ai/test` connection-test endpoint.
- [ ] Add model discovery (Ollama, OpenAI-compatible) with manual fallback.
- [ ] Extend AI settings UI: provider-specific fields, test button, masked key,
      per-module description toggle with data-sent explanation.
- [ ] Add provider adapter unit tests.

### P3 — Unified frontend (Phase 3)
- [ ] Add a **Unified Report** view consolidating overview/architecture/infra/
      cost/security/reliability/testing/deployment/operations/overall.
- [ ] Add Settings → AI Providers navigation; keep the existing header quick-open.
- [ ] Ensure fake data is never shown; empty/error states everywhere.

### P4 — Audit fixes (Phase 4)
- [ ] Fix confirmed issues from the audit (see final report).
- [ ] Add missing tests for changed code.
- [ ] Re-run all builds/tests after each change.

### P5 — Docs (Phase 7)
- [ ] Update README (11 services, ShipCheck, BYOK providers, security).
- [ ] Update architecture docs to match implementation.
- [ ] Update/refresh `docs/openapi` if endpoints change.

### P6 — Final report (Phase 8)
- [ ] Write `docs/reports/14-unified-platform-engineering-audit.md`.
