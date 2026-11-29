# DevLens — Security Threat Model (Part 1)

All external repositories are **untrusted input**. The analysis engine uses static analysis only; it never runs the target application, its scripts, package installs, or Dockerfiles.

## 1. Assets being protected

- User API keys (AI provider keys) — never logged, never in reports/frontend.
- Temporary repo clones (may contain secrets) — isolated, cleaned after analysis.
- Analysis artifacts/IR — internal only.
- Host filesystem / Docker host — must not be reachable from repo content.
- Other users' jobs — cross-tenant isolation.

## 2. Threat table

| # | Threat | Vector | Mitigation |
|---|---|---|---|
| T1 | Arbitrary code execution | Malicious post-install/script/symlink content | Never execute repo content. Only `git clone` + static file reads. No shell interpretation. Deep `npm install`/`go mod`/`mvn` is **never** run. |
| T2 | Path traversal / file escape | Repo contains `../../` paths or symlinks pointing outside sandbox | Clone into a fresh, empty per-repo temp dir. Canonicalize+verify every opened path stays under the root (realpath containment). Reject unsafe symlinks (those escaping root). Never follow `..` outside root. |
| T3 | Zip-bomb / oversized repo / file-count bomb | Giant repo or many tiny files | Enforce `maxBytes` and `maxFiles` caps during traverse; abort acquisition cleanly and report `REPO_TOO_LARGE`. Shallow clone (`--depth 1`). |
| T4 | Resource exhaustion (parser CPU/RAM) | Adversarial file content | Per-file size cap (e.g. 5 MB). Per-parse timeout (e.g. 5s). Grammar parser workers run with bounded goroutine pool. Overall analysis deadline. |
| T5 | Secret leakage into logs/reports | Repo contains API keys/.env/connection strings | Redaction filter on all strings destined for logs/IR/reports (pattern + entropy-based detection). IR never stores credential values, only sanitised host/provider hints. |
| T6 | Internal filesystem path disclosure | Error messages/API responses reveal host layout | Public and internal errors are sanitised; never echo absolute paths of temp storage. Local-path sources are stored as opaque IDs, not exposed as host paths. |
| T7 | AI key exposure | Key in env/logs/frontend/env responses | Key accepted only via config write; never read back; never in logs; gateway/UI never echo it. Provider adapter loads key only in-process. |
| T8 | Unauthenticated internal calls | SSRF/between-service abuse | Internal API requires shared bearer token (env) + Docker network allowlist. Gateway is sole public ingress. |
| T9 | SSRF via URL source | User submits `https://169.254.169.254/...` or localhost | Gateway/Repository validate scheme=HTTPS, host allowlist (github.com default), resolve and verify IP is not loopback/link-local/private (unless local mode explicitly enabled). |
| T10 | Path traversal in local source mode | Local path request escapes intended root | Local mode is **disabled by default**; when enabled, requires explicit allowlisted root(s); path must resolve under an allowed root. |
| T11 | Dependency confusion / malicious mirror | Not applicable (we never fetch deps) | Explicitly out of scope because we don't execute/fetch package deps. |
| T12 | Symlink in repo pointing to /etc, host files | Repo-created symlink resolved on host | We **do not follow** symlinks for content; any symlink is treated as metadata and never resolved outside the sandbox. |
| T13 | Temp storage residue | Repos persist after analysis | Auto-cleanup after job completes/fails; TTL sweeper; manual release endpoint. |
| T14 | Replay / CSRF on public API | Attacker replays submit | Stateless gateway with rate limiting; job IDs are server-generated UUIDs; no session state in v1 (future auth adds tokens). |
| T15 | Schema poisoning / malformed IR between services | One service sends malformed IR | Strict schema validation at every ingestion boundary; mismatched `schemaVersion` is a hard failure; contract tests cover malformed payloads. |

## 3. Security architecture decisions

- **Sandboxing**: repository processing runs inside the `repository` container with a read-only root filesystem where possible, a dedicated (ephemeral) volume, no network egress except outbound HTTPS for `git clone` from allowlisted hosts, no privileged mode.
- **Separation**: temp clone store, artifact store, and per-service SQLite volumes are separate, so a compromise of one does not leak another.
- **No execution guarantee**: enforced by (a) not shelling out to interpreters, (b) no `git submodule`/hooks, (c) never treating repo files as scripts, (d) CI test asserting the analysis runs without any exec of repo files.
- **Least privilege**: containers run as non-root user; only gateway binds public port.
- **Secrets**: AI keys live in user-local config/env only; never committed; never in container images; documented in AI configuration guide.

## 4. Verification (tests)

- Fixtures crafted to trip T1–T15 (see testing strategy): malicious symlink, path-traversal names, oversized repo, many-files bomb, secret-in-repo, loopback-URL source, malformed IR.
- Tests assert no code execution, no escape, no secret leak, clean cleanup.
