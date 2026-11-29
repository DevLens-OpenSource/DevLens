# DevLens — Architecture Design Overview (Part 1: RepoMap)

**Status:** Proposed for review — Phase 1 deliverable. No implementation yet.
**Scope:** Part 1 (RepoMap) only. InfraWise and ShipCheck are designed-for but not implemented.

---

## 1. Purpose

DevLens intends a URL or local path, retrieves the repository, statically analyses it, and produces an interactive architecture visualisation plus downloadable reports. This document is the top-level architecture design for Part 1.

## 2. Non-negotiable principles

1. Correctness over speed — never fabricate facts; mark anything not provable as `unknown`/`unsupported`.
2. Security over convenience — every external repo is untrusted input; no code execution, ever.
3. Clear service boundaries with explicit API contracts.
4. Low operational complexity — no broker, no distributed DB, no magic.
5. Extensibility without premature abstraction.
6. Static analysis is the source of truth; AI is optional and labelled as distinct from discovered facts.
7. No hardcoded secrets; AI disabled by default; user-owned keys only.
8. Automated tests for every critical component.

## 3. High-level architecture

```mermaid
flowchart LR
    subgraph Client
        UI[React + TS + Vite + React Flow]
        CLI[Go CLI - future]
    end

    subgraph Public
        GW[API Gateway]
    end

    subgraph Services
        ORCH[Analysis Orchestrator]
        REPO[Repository Service]
        CODE[Code Analysis Service]
        GRAPH[Architecture Graph Service]
        REPT[Report Service]
        AI[AI Integration Service - optional]
    end

    subgraph Data
        DB1[(per-service SQLite)]
        DB2[(Artifact store - local disk)]
        DB3[(Temp repo storage)]
    end

    UI --> GW
    CLI --> GW
    GW --> ORCH
    GW --> REPO
    GW --> GRAPH
    GW --> REPT
    GW --> AI

    ORCH --> REPO
    ORCH --> CODE
    ORCH --> GRAPH
    ORCH --> REPT
    ORCH --> AI

    REPO --> DB3
    CODE --> DB2
    GRAPH --> DB1
    REPT --> DB1
    ORCH --> DB1

    REPO -- git clone -> GH[(GitHub / source control)]
    AI -- optional provider API -> AP[(Anthropic / OpenAI-compatible / Gemini / local)]
```

## 4. Key architectural decisions and rationale

### 4.1 Service granularity
Seven services are proposed. Each maps to a single owner boundary. We accept the operational cost of more containers in exchange for independent deploy/test and a clean extensibility story. If oper cost becomes a problem, services can be folded into shared binaries later **without changing their API contracts**, so this is reversible.

### 4.2 Report Service re-scoping (correction to brief)
The brief assigned “provide graph data to the frontend” to Report Service. We **re-assign** that to the Architecture Graph Service, which owns graph construction and serving. Report Service owns report generation (JSON/Markdown) and exports only. This keeps data ownership with the producer.

### 4.3 Communication model — no broker (correction/justification)
Analysis is long-running; the temptation is to add Kafka. We deliberately **do not** introduce a broker.

- The client submits a job; the gateway returns `202 Accepted` with a job id and a status endpoint.
- The orchestrator drives a **synchronous internal HTTP pipeline** with generous, dedicated timeouts over the private network.
- Job state is persisted in the orchestrator's own store, so the pipeline can be resumed/queried; the client polls status.
- The reasoning: a broker adds deployment, ordering, and failure complexity for zero functional gain at this scale. If analysis must horizontally scale later, we can insert a queue behind the **same** orchestrator interface without touching other services.

### 4.4 Lightweight persistence

- Each service owns its own SQLite database. **No shared database across services.**
- All cross-service data flows over HTTP APIs; the IR is passed as payloads.
- Repository storage (temp clones), analysis artifacts (parsed IR), and service state are stored in **separate directories/volumes**.
- Persistence is behind small storage interfaces so an implementation can later evolve to Postgres or object storage without ripple.

### 4.5 Long-running analysis vs HTTP timeouts
A single fat "parse everything" request from orchestrator → code service could exceed proxy timeouts. Mitigations:
- The code service exposes **idempotent, bounded units of work** (discover files, analyse a batch of files, detect languages, infer endpoints).
- The orchestrator fans out across bounded batches and aggregates.
- Internal clients use timeouts measured in minutes, and health checks keep LBs honest.

### 4.6 Tree-sitter and parsing extensibility
- Parsing uses `go-tree-sitter` (official bindings) with per-language grammar libraries.
- Each language/framework gets an **adapter**: language detection → grammar load → CST walk → IR extraction.
- Support is honest: adapters we implement and test are listed; anything else reports `unsupported`.
- Languages without a Tree-sitter grammar (initially) use a conservative **regex/heuristic fallback adapter marked low-confidence, or `unsupported`.

### 4.7 IR is the contract
All modules consume/produce the versioned **DevLens IR**. See `05-devlens-ir-schema.md`. This is what lets InfraWise/ShipCheck plug in later without a rewrite: they become new adapters/consumers of the same model.

### 4.8 AI isolation
- AI Integration Service is **disabled by default**; no key shipped, none embedded.
- Users enable it and supply their own provider+key via env/local config.
- Provider adapters abstract request/auth differences; keys never logged, never in reports or frontend responses.
- AI output is always labelled `generated`/`interpretation`, distinct from `discovered` static facts.

## 5. Extensibility for InfraWise / ShipCheck

- **InfraWise** = new analysis adapters (infra scanning) feeding the IR + new graph views. Gateway gains new routes; orchestrator registry gains a new phase. No core change.
- **ShipCheck** = new analysis adapters (readiness heuristics) + consumption of existing IR/API data. Same extension path.
- The orchestrator maintains a **pipeline registry**: adding a module is registering new analysis steps and result consumers.

## 6. Risk register (top items)

| Risk | Impact | Mitigation |
|---|---|---|
| 7 services raise ops complexity | Medium | Reversible grouping; contracts stable; compose local dev |
| Long-running analysis vs timeouts | High | Bounded work units; internal long timeouts; status polling |
| Tree-sitter cgo native libs complicate build | Medium | Multi-stage Docker builds; pinned grammar versions; build matrix CI |
| Untrusted repo supply-chain attack | High | Sandboxed clone; size/depth limits; no execution; path/symlink hardening; secret redaction |
| OneDrive path causes file-lock/flaky builds | Low | Recommend building from a non-synced working copy |
| IR schema drift breaks future modules | High | Explicit versioning, validation, contract tests |

## 7. What this document family contains

1. `01-overview.md` (this file)
2. `02-microservices-matrix.md`
3. `03-system-architecture.md`
4. `04-service-communication.md`
5. `05-devlens-ir-schema.md`
6. `06-api-specifications.md`
7. `07-repo-structure.md`
8. `08-security-threat-model.md`
9. `09-testing-strategy.md`
10. `10-phased-implementation-plan.md`
