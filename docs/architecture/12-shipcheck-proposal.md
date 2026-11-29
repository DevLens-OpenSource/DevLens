# ShipCheck — Implementation Proposal (Part 3)

Status: **Proposal — awaiting approval.** No implementation code written.

## 1. Existing architecture assessment (verified against code)

DevLens today is 9 Go microservices behind a gateway, with a versioned IR (1.1.0), PostgreSQL persistence, and an optional AI service:

| Service | Role | Reusable for ShipCheck |
|---|---|---|
| repository | acquire/scan (URL allowlist, local-path opt-in) | Safe file access + manifest; reuse for reading files |
| codeanalysis | language + infrastructure analyzers (Go AST, Java, Python, Node, infra-deep) | **The analyzer registry pattern** (`Analyzer` interface, `Register`, `ForFile`) is the exact model a security/readiness rule engine needs |
| orchestrator | job pipeline: acquire → discover → graph → report → infrawise (optional) | The optional, non-fatal step pattern is the template for adding a shipcheck step |
| graph / report | RepoMap graph + markdown/json reports | Report generation pattern reusable for ShipCheck export formats |
| infrawise | infrastructure intelligence (recommend/pricing/optimize) | Deployment/operations evidence; its Postgres store + `Ready()` pattern is the template for ShipCheck persistence |
| ai | optional BYOK provider-independent AI | Reuse verbatim for optional finding explanation/remediation |
| gateway | routing, rate limit, CORS, correlation propagation | Add `/api/v1/shipcheck` route |
| shared | IR, errors, httpx, logging, redact, db, crypto | Redaction (never expose secrets) and httpx envelope reused |

**Key facts observed:**
- IR `1.1.0` with `SupportsVersion` accepting 1.0.0/1.1.0; `Dependency` has no `version` field today (additive change needed for vulnerability checks).
- Analyzer registry is clean and extensible — a rules engine maps directly onto it.
- Orchestrator already treats InfraWise as optional + non-fatal; ShipCheck will follow the same pattern so RepoMap never regresses.
- Frontend has a `Mode` toggle (`repomap` / `infrawise`) with a distinct accent per module (teal vs lilac). ShipCheck adds a third mode.
- Design tokens: ink/panel/amber/teal/lilac/muted/code/edge — keep ShipCheck distinct within the same system.
- CI runs Go tests for all services + frontend typecheck/test/build + compose E2E. ShipCheck integrates into all three.

## 2. Reusable RepoMap & InfraWise capabilities

- **Analyzer/rule registry** — copy the `Analyzer` interface contract for `Rule` implementations.
- **Repository service** — reuse `file` endpoint + manifest for fixture-safe file reads.
- **InfraWise** — its `InfraResources` + deployment/ops evidence is consumed directly for the Deployment and Operations categories (do not re-parse).
- **AI service** — reuse for optional explanation/remediation; disabled by default; BYOK.
- **Postgres store + readiness** — replicate the `pg_store` + `Ready()` pattern.
- **Orchestrator optional step** — add a non-fatal `shipcheck` step.
- **Frontend mode toggle + accent** — extend to a third mode.
- **Gateway route** — add `/api/v1/shipcheck`.

## 3. New service boundaries

Add **one dedicated `shipcheck` service** (mirrors the InfraWise decision; avoids 5 new microservices). Internal packages:

- `shipcheck/rules` — the deterministic rule engine (subpackages: `security`, `reliability`, `testing`, `deployment`, `operations`).
- `shipcheck/findings` — the finding model, severity/confidence semantics, suppression/exceptions.
- `shipcheck/deps` — dependency vulnerability adapter + versioned local advisory dataset.
- `shipcheck/assessment` — category status + weighted readiness score (documented formula).
- `shipcheck/report` — JSON / Markdown / SARIF export.
- `shipcheck/api.go`, `main.go`, `pg_store.go` — HTTP API, Postgres persistence, readiness.

**Decision rationale:** security/reliability/testing/deployment/ops all share one input (IR + file config) and one output (findings + assessment). One service with clear internal packages keeps ownership clean and deployment simple, matching the approved InfraWise pattern.

## 4. Shared IR changes (additive, minimal)

- Add optional `Version` field to `ir.Dependency` (e.g. `"1.2.3"` or `"*"`). This is additive; IR stays 1.1.0 and `SupportsVersion` unchanged.
- ShipCheck consumes the existing envelope (`Components`, `Dependencies`, `InfraResources`, `APIEndpoints`, `Repository`) + requests specific files via the repository service as needed.
- No new IR envelope fields are required for findings; ShipCheck keeps its own versioned findings model (like InfraWise's domain model).

## 5. Security rule engine design

Deterministic, versioned rules implementing a `Rule` interface (input: IR + file reader + context; output: findings). Rules are registered via the same pattern as analyzers.

**Secrets & sensitive info** (never display full values — always redact):
- Hardcoded API keys / credentials / tokens (regex + entropy, using existing `redact`).
- Private keys & certificates (PEM patterns).
- DB connection strings containing credentials (URI with userinfo).
- Sensitive config accidentally committed.

**Application security:**
- SQL / command injection patterns where detectable.
- Path traversal patterns.
- Insecure crypto (weak/obsolete algorithms).
- Weak password handling.
- Insecure auth / permissive CORS / missing security headers.

**Dependencies:**
- Extract dependency names+versions (extend existing analyzers to populate `Dependency.Version`).
- Match against a **versioned local advisory dataset** (name + version + status). Clearly distinguish **outdated** from **confirmed vulnerability**; never claim a vulnerability solely because a dependency is old. Include dataset source + last-updated date.

## 6. Reliability & operational assessment design

Rules inspect code/config deterministically and report only what is evidenced. Examples:
- Missing request timeouts, unsafe retry loops, missing graceful shutdown.
- Missing health/readiness or liveness config (where detectable).
- Missing DB pool/connection limits.
- Missing resource requests/limits in deployment config (reuse InfraWise data).
- Missing structured logging / log levels / correlation IDs / metrics / tracing / alerting / backup config.
- Distinguish **configuration evidence** from **proof a system works** (never assert monitoring/backup functions without evidence).

## 7. Dependency vulnerability data strategy

- Bundle a **clearly versioned local advisory dataset** (e.g. `shipcheck/deps/data/advisories.json` with `source`, `version`, `lastUpdated`).
- No network calls by default; optional adapters can be added later (transparent and never required locally).
- Findings cite the dataset source + date and whether the match is confirmed/potential/uncertain.

## 8. Finding model & risk scoring

**Finding** fields: `id`, `category` (security|reliability|testing|deployment|operations), `title`, `description`, `severity` (critical|high|medium|low|informational), `confidence` (confirmed|potential|uncertain), `file`/`lineStart`/`lineEnd`, `evidence`, `why`, `remediation`, `references`, `suppressed` (for documented exceptions).

**Assessment:** per-category status = pass / fail / unknown / not-applicable. Overall readiness score uses a **documented weighted formula** with explicit limitations. **A missing check never silently counts as a pass** — it is `unknown` and shown. Passing ShipCheck does not guarantee production safety (stated in UI + report).

## 9. Database & persistence

- New Postgres table `shipcheck_reports` (`id`, `job_id`, `report JSONB`, `created_at`).
- Same migration + `Ready()` pattern as InfraWise; no schema conflicts.

## 10. API contracts

Public (via gateway `/api/v1`):
- `POST /shipcheck/analyze` — body: IR + optional assumptions → `ShipCheckReport` (202 sync).
- `GET /shipcheck/{id}` — report.
- `GET /shipcheck/{id}/findings` — findings (supports severity filter).
- `GET /shipcheck/{id}/assessment` — category statuses + score.
- `GET /shipcheck/{id}/export?format=json|markdown|sarif` — export.

Internal: orchestrator calls `POST /internal/v1/shipcheck/analyze` as an optional step.

## 11. Frontend architecture & screens

Add a third mode (`shipcheck`) with its own accent, reusing the design system and the existing mode toggle. Screens:

1. **Readiness Overview** — category statuses, score + its documented formula, critical blockers, high-priority findings, analysis history.
2. **Security Center** — security findings with severity filters, evidence, affected source locations, remediation.
3. **Reliability Center** — reliability/resilience gaps + config evidence.
4. **Testing & CI Center** — test inventory + execution evidence + coverage evidence (only what is actually available) + CI/CD gaps.
5. **Deployment Center** — deployment/container/K8s findings (reusing InfraWise evidence).
6. **Operations Center** — logging/monitoring/tracing/backup findings.
7. **Finding Details** — modal with evidence, risk, remediation, suppression toggle.

All real data from the ShipCheck API; no fake findings/placeholder dashboards.

## 12. CLI / CI / SARIF strategy

- **CLI** (`shipcheck` binary) talks to the service via HTTP; local use never requires CI.
- **CI**: GitHub Actions job runs shipcheck against the repo and **fails on confirmed Critical findings** (configurable quality gate).
- **SARIF** output endpoint for compatible code-scanning/security tools.
- JSON / Markdown exports (reuse report patterns).

## 13. Security considerations

- ShipCheck is **read-only**: it identifies and recommends; never modifies source.
- Never execute repository code, Dockerfiles, manifests, or Terraform plans.
- Never expose detected secrets (full values) in findings/logs/reports/frontend.
- No external source-code transmission by default; optional AI / vulnerability-data calls are explicit and user-consented.
- Bound parsing; preserve evidence and provenance on every finding.

## 14. Testing & validation strategy

- Unit: each rule against fixtures (secrets, injection, missing timeouts, etc.); assessment scoring; SARIF/JSON/Markdown exporters.
- Contract: OpenAPI for new endpoints; IR 1.1.0 compatibility; finding schema.
- Integration: shipcheck service against Postgres + real HTTP handlers.
- E2E: extend `scripts/e2e.sh` to assert a shipcheck report exists and is served.
- Frontend: Vitest for new views.
- Security: verify no secrets are ever printed; no exec; no external calls by default.

## 15. Implementation phases & exit criteria

- **Phase A — IR + rules engine + deps:** add `Dependency.Version`; build `rules` engine (security/reliability) + findings model + deps advisory adapter. Exit: unit-tested; RepoMap green.
- **Phase B — shipcheck service:** assessment, report exporters (JSON/Markdown), Postgres store, orchestrator step, gateway route. Exit: E2E returns a full ShipCheckReport.
- **Phase C — frontend + SARIF:** six screens + Finding Details; SARIF export; suppression. Exit: typecheck/tests/build green; real-data UI verified.
- **Phase D — CLI/CI/docs:** CLI, GH Actions quality gate, OpenAPI, contributor guide, fixtures, README. Exit: full suite green; documented.

## 16. External infrastructure / credentials / paid dependencies

- **None required. Nothing paid.**
- Local advisory vulnerability dataset is bundled (versioned, free).
- AI and any live vulnerability data are optional, explicit, and user-consented; never required for core assessment.

## 17. Architectural risks / conflicts

- Adding `Dependency.Version` is additive and guarded by existing `SupportsVersion`; contract tests will cover it.
- New optional orchestrator step follows the proven non-fatal InfraWise pattern; no RepoMap regression risk.
- ShipCheck must not re-parse infra — it consumes InfraWise evidence, keeping a single source of truth.
- Rule engine must avoid false-positive severity claims by defaulting to `uncertain`/`potential` and requiring evidence.

---
**Proposal ready for review. I will not implement until you approve.**
