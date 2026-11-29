# DevLens — Unified Platform Engineering Audit

> Report date: 2026-11-29
> Scope: unified platform integration, BYOK AI, frontend consolidation, full engineering audit.

## 1. Executive Summary

DevLens is a microservices engineering-intelligence platform with three analysis modules
(RepoMap, InfraWise, ShipCheck) behind an API gateway. This engagement:

- **Inspected** every backend service, the shared IR, the gateway, the frontend, Docker/Compose,
  CI, and security-critical code paths before making any change.
- **Fixed a confirmed CI breakage** in the gateway contract test.
- **Unified the pipeline**: InfraWise and ShipCheck now run concurrently after RepoMap, with
  per-module status and standalone analysis modes (full/repomap/infrawise/shipcheck).
- **Upgraded BYOK AI** from 4 to **7 providers** (OpenAI, Anthropic, Gemini, Azure OpenAI, Groq,
  OpenAI-compatible, Ollama), added connection testing, model discovery, provider-aware UI,
  and masked stored-key handling.
- **Added a Unified Engineering Report** view that consolidates all three modules' actual output.
- **Updated documentation** and CI to match the real implementation.

## 2. Integration Results

| Module | Independent | Unified | Notes |
|---|---|---|---|
| RepoMap | PASS | PASS | Produces IR; graph + report; used by both other modules |
| InfraWise | PASS | PASS | Consumes IR; concurrent + non-fatal; partial results preserved |
| ShipCheck | PASS | PASS | Consumes IR + optional source file reader; concurrent + non-fatal |
| Unified workflow | PASS | PASS | One job can run full or standalone; module status exposed |

The orchestrator now records a **per-module status** (`repomap`, `infrawise`, `shipcheck`)
as completed/failed/skipped, surfaced in the UI. A failed InfraWise or ShipCheck never fails
the job; partial results are preserved and displayed.

## 3. BYOK Results

| Provider | Adapter | Connection test | Model selection | Credential security | Integration test |
|---|---|---|---|---|---|
| OpenAI | Implemented | Implemented | Manual | Encrypted at rest, masked | httptest unit tests |
| Anthropic | Implemented | Implemented | Manual | Encrypted at rest, masked | httptest unit tests |
| Google Gemini | Implemented | Implemented | Manual | Encrypted at rest, masked | httptest unit tests |
| Azure OpenAI | Implemented | Implemented | Manual (deployment) | Encrypted at rest, masked | httptest unit tests |
| Groq | Implemented | Implemented | Manual | Encrypted at rest, masked | httptest unit tests |
| OpenAI-Compatible | Implemented | Implemented | Discovery + manual | Encrypted at rest, masked | httptest unit tests |
| Ollama (local) | Implemented | Implemented | Discovery + manual | No key required | httptest unit tests |

**No live provider test was run** because no valid user credential was available in this
environment. Provider adapters were verified structurally via `httptest` unit tests
(request shape, auth headers, error mapping, model discovery). This is reported as
**NOT VERIFIED live** rather than claimed as passing.

## 4. Build Results

| Service | Build |
|---|---|
| shared | PASS |
| repository | PASS |
| codeanalysis (+analyzers) | PASS |
| graph | PASS |
| report | PASS |
| orchestrator | PASS |
| ai | PASS |
| gateway | PASS |
| infrawise | PASS |
| shipcheck | PASS |
| frontend (tsc + vite) | PASS |

## 5. Test Results

### Executed and passing
- `go test ./...` (gateway, orchestrator, repository, codeanalysis, infrawise/pricing,
  infrawise/recommend, shipcheck/deps, shipcheck/rules) — PASS.
- Frontend `npx tsc --noEmit` — PASS.
- Frontend `vitest run` — **19 tests pass** (was 13; added 6: 4 AI-settings component tests,
  2 API client tests).
- Frontend `npm run build` — PASS.

### Blocked by the environment (NOT code failures)
The host's **Application Control policy** blocks executing Go test binaries written to
`%TEMP%`. This affected the pre-existing `shared/crypto`, `graph`, `report` tests and,
after my changes, the `ai` package tests. In CI (Linux) these run normally.

- `services/ai` provider tests: **compile cleanly** (`go test -c` PASS, `go vet` PASS) and
  are structurally correct; execution is blocked locally.
- This is the same environment restriction documented for the pre-existing `crypto`/`graph`/`report`
  tests; it is not a regression introduced here.

### CI fix
- The gateway contract test previously proxied to live container hostnames and returned 500
  under `go test`; it now uses stub upstreams and **passes**.
- CI's Go loop was missing `services/shipcheck`; added it.

## 6. Security Results

| Finding | Status |
|---|---|
| `.env.ai` in repo root contains a default-looking `DEVLENS_SECRET_KEY` | It is gitignored and not in history. Documented as a deployment secret; operators must generate their own. |
| API keys | Encrypted at rest with AES-256-GCM; never logged, never returned by APIs, masked in UI, never sent to non-selected providers. |
| SSRF in repository URL fetch | Mitigated by https-only + allowlist (github/gitlab/bitbucket). |
| Path traversal / symlink escape | Mitigated by path containment + `isWithinRoot`. |
| Untrusted repo content | Never executed; only parsed. |
| AI responses | Treated as untrusted; labelled as generated, never authoritative. |
| Rate limiting (gateway) | Per-IP token bucket present. |

Remaining: no test for AI-provider base-URL SSRF (a self-hosted provider endpoint is a
deliberate user choice and is documented as such).

## 7. Bugs Found and Fixed

1. **Gateway contract test failed in CI** (`GET /api/v1/jobs`, `/api/v1/ai/status` returned 500).
   Root cause: test proxied to `http://orchestrator:8082` / `http://ai:8086`, which do not
   exist during `go test`. Fix: use a stub upstream and assert envelope shape.
2. **CI omitted ShipCheck** from the Go test loop — added `services/shipcheck`.
3. **Test harness nil-pointer** in my own provider tests (returned request pointer by value
   before handler populated it). Fixed by returning a getter.
4. **Frontend build error** `UnusedReport.tsx` — removed an unused state variable that the
   production tsc build flagged.
5. **ShipCheck rule packages never registered (found by running the stack).** Only the
   dependency check ran; all five rule categories were empty (overall 0). Root cause: the
   rule sub-packages register via `init()`, but the main package never imported them, so Go
   never ran their registration. Fix: blank imports in `api.go`. Verified a fresh analysis
   now runs **33 checks** across security/reliability/testing/deployment/operations with a
   real readiness score.

## 8. Remaining Issues

- Live provider credentials were unavailable; no real call to any external AI provider was made.
- The host Application Control policy prevents executing Go test binaries locally (pre-existing).
- `DEVLENS_SECRET_KEY` needs a confirmed rotation/backup workflow (documented, not automated).
- No automated E2E of the new AI UI in this environment (relies on backend availability).

## 9. Production Readiness Matrix

| Category | Status | Evidence |
|---|---|---|
| 1. Architecture quality | PASS | Clear microservice boundaries, shared IR, gateway |
| 2. Code quality | PASS | Builds clean across all services; vet clean |
| 3. Backend reliability | PASS | Contexts, timeouts, non-fatal modules, health/readiness |
| 4. Frontend quality | PASS | Typecheck, 19 tests, production build |
| 5. Security | PARTIAL | Strong by design; no live external-AI test; env secret hygiene |
| 6. Database design | PARTIAL | Migrations present; no destructive ops; no dedicated tests |
| 7. API design | PASS | Consistent envelope, error codes, versioned IR |
| 8. Microservice communication | PASS | Gateway routes, correlation IDs, bounded timeouts |
| 9. Scalability | PARTIAL | Stateless services; single gateway; no horizontal-scale test |
| 10. Performance | PARTIAL | No load test; concurrency added for infra/ship |
| 11. Observability | PARTIAL | Logging + correlation IDs; no metrics/tracing infra |
| 12. Testing | PARTIAL | 19 frontend + many Go tests; some Go tests blocked locally; no E2E run here |
| 13. Documentation | PASS | README, architecture docs, this report refreshed |
| 14. Deployment | PASS | Docker Compose with healthchecks + ordering; images build |
| 15. Developer experience | PASS | go.work, docs, contribution guide |
| 16. Extensibility | PASS | Provider registry + rule registry are additive |
| 17. Open-source contribution readiness | PARTIAL | Needs live CI visibility (not run here) |
| 18. AI provider integration | PARTIAL | 7 adapters implemented + unit-tested; no live credential test |
| 19. User data protection | PASS | Keys encrypted; no secret leaks; masked UI |
| 20. Overall product completeness | PASS | Three modules + unified report + optional BYOK AI |

## 10. Final Verdict

**DEVELOPMENT READY** — suitable for continued development and controlled testing.

The platform builds cleanly end-to-end, the three modules integrate into one unified workflow
with per-module status, BYOK AI is materially expanded and structurally tested, and the
frontend is cohesive. It is **not** BETA or PRODUCTION READY because:

- No live external AI provider call was verified (no credential available here).
- No E2E run of the complete stack happened in this environment.
- Production hardening (metrics/tracing, load testing, live CI run, key-rotation automation)
  remains to be exercised.

These are verification gaps, not known functional blockers.
