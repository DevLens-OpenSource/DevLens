# DevLens — Testing Strategy

## 1. Test pyramid

- **Unit tests** (Go, per service): pure logic — IR transformation, language detectors, adapters, redaction, validation, graph assembly.
- **Integration tests**: each service against a real (SQLite/disk) backend and real HTTP handlers with a test client; no external network.
- **Contract tests**: each internal/public endpoint validated against its OpenAPI spec; IR envelope validated against JSON schema.
- **Frontend tests**: Vitest + React Testing Library for views/components; graph rendering smoke tests.
- **End-to-end**: orchestrator-driven happy path in a compose environment; a real GitHub repo (optional flag) or local fixture; asserts full pipeline.

## 2. Fixtures (required by brief)

| Fixture | Languages / stack | Purpose |
|---|---|---|
| `java-spring-monolith` | Java + Spring Boot | endpoint detection, component extraction, framework detect |
| `java-spring-microservices` | Java + Spring Boot, multiple services | service-to-service dependency graph |
| `nodejs-app` | JS/TS, Node | modules/imports, package.json deps |
| `python-app` | Python | modules/imports/venv |
| `docker-compose-deploy` | Docker Compose | infra resource detection, container-ref edges |
| `k8s-deploy` | Kubernetes YAML | infra resource detection, deployment-to-service edges |
| `malformed` | mixed | parser robustness on broken files |
| `large` | generated | size cap enforcement, progress |
| `security` | crafted | threat model T1–T15 |
| `empty` | none | graceful “no architecture found” |

## 3. Security test cases

- Path traversal names (`../`, absolute paths) in repo → rejected.
- Symlink pointing outside sandbox → not followed.
- Oversized repo / too many files → aborts with `REPO_TOO_LARGE`.
- Secret strings in repo → redacted from logs/IR/report.
- `https://169.254.169.254/` / loopback source → rejected.
- Malformed IR between services → rejected by schema version.
- Assert **no exec**: analysis of a fixture containing a benign `touch marker` script yields no `marker` file in the host/artifact store.

## 4. AI-disabled & AI-configuration tests

- With no config: AI endpoints return `AI_DISABLED`; full pipeline still completes without AI.
- User-provided config: key accepted, not echoed by GET; masked `****` only.
- Provider failure (timeout/401/500) → report/UI labelled; pipeline never fails because AI failed; AI output clearly labelled `interpretation`.
- Key never in logs (assert log capture has no key substring).

## 5. Graph correctness tests

- Known IR input → assert expected nodes/edges, no duplicates, correct direction, evidence attached.
- Filtering (by language/type), query, drill-down return expected subsets.

## 6. Report tests

- JSON/Markdown render from a known graph; assert evidence line numbers appear.
- Download returns file with correct Content-Type/Disposition.

## 7. API contract tests

- Generated client/compliance against OpenAPI: required fields, error codes, pagination bounds, payload size limit.

## 8. CI orchestration

GitHub Actions: (1) lint + unit; (2) integration + contract; (3) build images + compose up + e2e; (4) frontend tests. Each service's Docker image is built independently.
