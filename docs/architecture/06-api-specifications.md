# DevLens — API Specifications

## 1. Conventions

- Base path: `/api/v1` (public), `/internal/v1` (service-to-service, not exposed).
- All public responses use a consistent envelope:
```json
{ "data": ..., "meta": { "correlationId": "...", "pagination": {...} } }
```
- Errors:
```json
{ "error": { "code": "REPO_TOO_LARGE", "message": "Human-safe message", "details": {...} } }
```
- Validation/error codes: `BAD_REQUEST`, `UNAUTHORIZED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT`, `RATE_LIMITED`, `PAYLOAD_TOO_LARGE`, `UNSUPPORTED`, `AI_DISABLED`, `INTERNAL`.
- IDs: opaque UUIDs/strings; never reveal filesystem paths.
- Pagination: `?limit=&offset=` for list endpoints, default 50, max 500.
- Versioning: `/v1` path segment; breaking changes bump to `/v2` (kept simultaneously for a period).

## 2. Public API (gateway-exposed)

### 2.1 Submit repository analysis
`POST /api/v1/repos`
```json
// request
{
  "source": { "type": "github|local", "url": "https://github.com/owner/repo", "localPath": "C:/path" },
  "analysis": { "full": true, "selective": ["languages","dependencies"] },
  "depth": 1,
  "maxFiles": 50000,
  "maxBytes": 1073741824
}
```
- `local` only valid when gateway is configured to allow local paths (off by default; env flag).
- Response `202 Accepted`: `{ "data": { "jobId": "uuid", "statusUrl": "/api/v1/jobs/{id}" } }`.
- Validations: URL scheme must be `https`; host must be allowlisted (`github.com` default); local path must exist at *service*-side (not client-side).

### 2.2 Job status
`GET /api/v1/jobs/{jobId}`
```json
{
  "data": {
    "jobId": "uuid",
    "status": "pending|acquiring|analysing|assembling|completed|failed|cancelled",
    "progress": 0.42,
    "steps": [ { "name": "discover", "status": "done", "detail": "..." } ],
    "timestamps": {...},
    "errors": [ { "code": "...", "message": "..." } ],
    "result": { "graphId": "uuid", "reportId": "uuid" }
  }
}
```

### 2.3 Graph
`GET /api/v1/graphs/{graphId}?view=repository|component|api|data&language=&type=&q=`
```json
{
  "data": {
    "graphId": "uuid",
    "view": "component",
    "nodes": [ { "id": "...", "type": "...", "label": "...", "meta": {...} } ],
    "edges": [ { "id": "...", "source": "...", "target": "...", "kind": "...", "label": "..." } ]
  }
}
```

### 2.4 Component detail
`GET /api/v1/graphs/{graphId}/nodes/{nodeId}`
Returns component metadata + incoming/outgoing dependencies + source evidence.

### 2.5 Reports
- `POST /api/v1/reports` `{ "graphId": "uuid", "format": "json|markdown" }` → `202 {reportId}`
- `GET /api/v1/reports/{reportId}` → report metadata.
- `GET /api/v1/reports/{reportId}/download` → file (Content-Disposition attachment).

### 2.6 Source/security
- `GET /api/v1/repos/{sourceId}` → source metadata (never internal paths; local paths shown relative/reversed).
- `DELETE /api/v1/repos/{sourceId}` → release storage.

### 2.7 AI config (user-scoped, guarded)
- `GET /api/v1/ai/config` → `{ enabled: bool, provider: nullable, model: nullable }` (never returns the key).
- `PUT /api/v1/ai/config` accepts `{ enabled, provider, model, apiKey? }`; clearing `apiKey` removes it.
- Requires the UI/gateway to never echo the key; the service confirms by returning `configured: true` only.

## 3. Internal service API (service-to-service)

All require internal bearer token + allowlisted network. All are idempotent or explicitly noted.

| Method | Path | Service | Purpose |
|---|---|---|---|
| POST | `/internal/v1/acquire` | R | acquire source; body `{sourceRef, limits}`; returns `{sourceId, manifest}` |
| DELETE | `/internal/v1/acquire/{sourceId}` | R | release source |
| GET | `/internal/v1/acquire/{sourceId}` | R | status |
| POST | `/internal/v1/analysis/discover` | C | returns file manifest |
| POST | `/internal/v1/analysis/languages` | C | detect langs |
| POST | `/internal/v1/analysis/parse` | C | parse batch, returns IR fragments |
| POST | `/internal/v1/analysis/infer` | C | infer endpoints/DB/messaging |
| POST | `/internal/v1/graphs` | Gr | build graph |
| POST | `/internal/v1/reports` | Rep | generate report |
| POST | `/internal/v1/ai/describe` | AI | optional descriptions |

## 4. Health

- `GET /healthz` liveness (always 200 when process up).
- `GET /readyz` readiness (checks DB + deps).

## 5. Rate limiting & size limits (gateway)

- Per-IP token bucket, default 60 req/min (configurable via env).
- Max request body 5 MB.
- Max job size enforced at repository layer (repo bytes / file count), configurable.

## 6. Real-time/socket

- Not in v1. UI polls job status. A future SSE/WebSocket upgrade would be added behind the same status endpoint.

## 7. OpenAPI

- Each service ships an OpenAPI 3.0 YAML under `docs/openapi/`.
- Gateway composes/stubs routes, validating against the upstream contract on wiring.
- Contract tests (see testing strategy) run against these specs.
