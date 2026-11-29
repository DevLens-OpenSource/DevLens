# DevLens — Service Communication Model

## 1. Transport principles

- **Synchronous HTTP/JSON** is the default. No message broker.
- All internal traffic is on a private Docker network; only the gateway is internet-facing.
- Every internal caller sets a **request timeout**; long operations are chunked into bounded units (see §4).
- Correlation IDs: the gateway generates `X-Correlation-Id`; every downstream service propagates it; it appears in all logs.

## 2. Public API flow (user story)

```mermaid
sequenceDiagram
    participant U as Developer (UI)
    participant G as Gateway
    participant O as Orchestrator
    participant R as Repository
    participant C as Code Analysis
    participant Gr as Graph
    participant Rep as Report

    U->>G: POST /v1/repos {url|localPath}
    G->>G: validate, size check, correlation id
    G->>O: POST /v1/jobs {sourceRef}
    O-->>G: 202 {jobId, statusUrl}
    G-->>U: 202 {jobId}

    U->>G: GET /v1/jobs/{id} (poll)
    G->>O: GET /v1/jobs/{id}
    O-->>G: {status}
    G-->>U: {status}

    Note over O,R,C,Gr,Rep: orchestrator drives pipeline
    O->>R: POST /v1/jobs/acquire
    R->>R: safe shallow clone, scan, verify
    R-->>O: {sourceId, treeSummary}

    O->>C: POST /v1/analysis/discover {sourceId}
    C-->>O: {fileManifest}
    O->>C: POST /v1/analysis/parse {batch}
    C-->>O: {irFragments}

    O->>Gr: POST /v1/graphs {jobId, irFragments}
    Gr-->>O: {graphId}

    O->>Rep: POST /v1/reports {jobId, graphId}
    Rep-->>O: {reportId}

    O-->>G: status=completed
    U->>G: GET /v1/graphs/{id}
    G->>Gr: GET /v1/graphs/{graphId}
    Gr-->>U: graph payload

    U->>G: GET /v1/reports/{reportId}/download
    G->>Rep: GET /v1/reports/{reportId}/download
    Rep-->>U: file
```

## 3. Internal endpoint contracts (conceptual)

| From | To | Method | Path | Purpose |
|---|---|---|---|---|
| O | R | POST | `/v1/acquire` | acquire source, returns sourceId + manifest |
| O | R | DELETE | `/v1/acquire/{sourceId}` | release temp storage |
| O | C | POST | `/v1/analysis/discover` | discover files |
| O | C | POST | `/v1/analysis/languages` | detect languages |
| O | C | POST | `/v1/analysis/parse` | parse batch → IR fragments |
| O | C | POST | `/v1/analysis/infer` | infer endpoints/DB/messaging |
| O | Gr | POST | `/v1/graphs` | build graph |
| O | Rep | POST | `/v1/reports` | generate report |
| O | AI | POST | `/v1/ai/describe` | optional descriptions |

All internal endpoints enforce bearer tokens shared via env (internal-only secret), plus allowlist at network layer.

## 4. Bounded work units & timeouts

- Analysis is built from idempotent, bounded batches (e.g. parse 200 files per call).
- Orchestrator tracks progress; each unit is retriable.
- Internal client timeout default: 60s per unit; configurable. No single internal call parses the whole repo.
- This avoids proxy/gateway timeout drops and makes partial progress visible.

## 5. Failure handling

- Non-2xx from any internal call marks the job `failed` with a structured error.
- Errors returned to the UI are generic and safe (no internal paths, no stack traces, no secrets).
- Orchestrator persists state before/after each step, so a crashed orchestrator can resume or at least report `failed` honestly.

## 6. Why not async messaging (again, decisively)

Adding Kafka/RabbitMQ today would add deployment, ordering, idempotency, and dead-letter complexity with no functional benefit at this scale. If/when horizontal scaling of analysis demands a queue, we insert one behind the orchestrator's existing step interface; no other service changes. Documented as a future, reversible decision.
