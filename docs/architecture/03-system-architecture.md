# DevLens — System Architecture (Part 1: RepoMap)

## 1. Deployment topology (local compose)

```mermaid
flowchart TB
    subgraph Edge
        UI[React+TS frontend
Vite dev server]
        CL[CLI - future]
    end

    subgraph Gateway
        GW[API Gateway
Go + chi]
    end

    subgraph Backend
        ORCH[Analysis Orchestrator]
        REPO[Repository Service]
        CODE[Code Analysis Service]
        GRAPH[Architecture Graph Service]
        REPT[Report Service]
        AI[AI Integration Service
optional, disabled by default]
    end

    subgraph Storage
        VOL_REPO[(temp repo volume)]
        VOL_ART[(artifact volume)]
        DB_ORCH[(orchestrator SQLite)]
        DB_GRAPH[(graph SQLite)]
        DB_REPT[(report SQLite)]
    end

    UI -->|HTTP/JSON| GW
    CL -->|HTTP/JSON| GW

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

    REPO -->|clone into safe dir| VOL_REPO
    CODE --> VOL_ART
    ORCH --> DB_ORCH
    GRAPH --> DB_GRAPH
    REPT --> DB_REPT

    REPO -->|git ls-remote/clone| GH[(GitHub)]
    AI -->|outbound HTTPS| AP[(Provider API)]
```

## 2. Per-service runtime notes

- **Gateway**: stateless; rate limit via in-memory token bucket (per-IP, configurable); enforces request-size caps; attaches `X-Correlation-Id`; returns uniform `{data|error, meta}` envelope.
- **Repository**: downloads via `git clone --depth 1 --single-branch --filter=blob:none` where possible (then materialised on demand), or full shallow clone; stores each repo in its own fresh, empty temp dir; enforces repo size and file-count caps during traversal; rejects unsafe symlinks and path escapes.
- **Orchestrator**: persists job state machine (`pending → acquiring → analysing → assembling → completed | failed | cancelled`). Runs pipeline registry: `[acquire -> discover -> parse -> infer -> buildGraph -> generateReports]`, each optional.
- **Code Analysis**: stateless workers; bounded units of work; a per-repo workspace key scopes results; writes IR fragments (JSON) into the artifact volume.
- **Graph**: consumes IR fragments; assembles Node/Edge sets; answers filter/query/drill-down.
- **Report**: renders from graph + IR; keeps line-number evidence; produces JSON + Markdown; supports download.
- **AI**: provider adapters; hidden by default; config from env or local file; never persisted into reports except as labelled `interpretation`.

## 3. Health checks

Every service exposes `GET /healthz` (liveness) and `GET /readyz` (readiness: DB writable, dependencies reachable). Compose uses these for restart/dependency ordering.

## 4. Observability

- Structured JSON logs (service, correlation_id, job_id, level, ts, msg).
- OpenTelemetry-ready hooks (trace IDs propagated via correlation IDs) but no external collector required for v1.
- Request logging at gateway captures status/latency per route.

## 5. Deployment/infra

- Dev: `docker compose up`, per-service Dockerfiles, multi-stage Go builds.
- Prod later: images published; compose overrides for env; health checks wired to orchestrator/load balancer; no k8s in scope for v1 (documented as future).
