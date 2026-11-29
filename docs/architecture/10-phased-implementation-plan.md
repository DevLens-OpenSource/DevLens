# DevLens — Phased Implementation Plan

The phases below are logical stages; they may overlap in time but each has a clear exit criterion. **Nothing is implemented until the architecture is approved.**

## Phase 2 — Core foundation (after approval)

Goal: stand up the skeleton with health checks, contracts, and repo acquisition.

- Establish monorepo layout (`docs/architecture/07`), Go module, shared libs.
- Implement shared contracts: IR Go types + JSON schema, envelope, error codes, API scaffolding.
- Implement Repository Service: safe clone (shallow), size/depth limits, path/symlink containment, status, cleanup, health checks.
- Implement orchestrator skeleton: job state machine, pipeline registry placeholder, status endpoint, health checks.
- Implement artifact storage interface + separation of volumes.
- Docker Compose for all services (health checks wired).
- Tests: unit for containment/limits, integration for acquire/status, contract for public/internal API.

**Exit:** `docker compose up` starts all services; a fixture repo can be acquired and its manifest returned; all health checks green; tests pass.

## Phase 3 — RepoMap implementation

Goal: real analysis for the initial ecosystem, graph, and UI.

- Code Analysis Service: file discovery, language detection, Tree-sitter framing, adapter registry, bounded parse units.
- Adapters, in order: Java/Spring Boot → JS/TS/Node → Python → Docker Compose → Kubernetes YAML. Each has fixtures + tests. Anything unimplemented reports `unsupported`.
- Inference: API endpoints, DB/messaging detection where feasible per framework.
- Architecture Graph Service: build nodes/edges, filtering, query, drill-down, evidence.
- Report Service: JSON/Markdown generation, evidence preservation, download.
- Frontend: React+TS+Vite+React Flow; Repository/Component/API/Data views; zoom/pan/search/filter/detail/export; consumes graph/report APIs only.
- E2E over the fixture matrix.

**Exit:** full pipeline (submit → progress → views → report) works in compose for Java/Spring, Node, Python, compose, k8s fixtures; unimplemented languages show honest “unsupported”.

## Phase 4 — Optional AI integration

Goal: user-owned AI, disabled by default, never required.

- Provider abstraction; adapters: Anthropic, OpenAI-compatible, Gemini, local endpoint.
- Config via env + local file; key storage, never logged/echoed.
- Describe/interpret endpoints; AI output labelled `interpretation`.
- Tests incl. AI-disabled, provider failure, key secrecy.

**Exit:** system fully works with AI disabled; with a real key it augments reports; no key leak.

## Phase 5 — Integration & validation

- Full multi-service E2E in compose; validate actual IR against known fixtures.
- Security test suite (T1–T15) green.
- Performance/limit checks (large repo fixture).

**Exit:** all suites green; manual tour of UI completes.

## Phase 6 — Documentation & release

- README, install/compose/CLI guides, architecture docs, API docs, AI config guide, contribution guide, security policy, LICENSE, example reports.
- Package images; prepare initial open-source release.

**Exit:** reproducible install; release artifacts tagged.

## Phase 1 notes

The above is the *implementation* plan. This document family (Phase 1) is the design to review. After approval, Phase 2 begins.
