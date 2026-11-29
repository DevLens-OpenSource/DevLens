# DevLens IR — Intermediate Representation Schema

**Version:** `1.1.0` (additive; `1.0.0` remains accepted by consumers)

This is the shared, versioned data contract for every DevLens module. It is the contract consumed by the architecture graph service, report service, and (optionally) AI service. Future modules (InfraWise, ShipCheck) must consume the same model.

## 1. Versioning rules

- The IR carries `schemaVersion` (semver) on every artifact envelope.
- Schemas change **additively** within a minor version: new optional fields are allowed; removing/renaming a field is a major version bump.
- All services validate the envelope version on ingestion; **unsupported** versions are rejected loudly rather than silently mis-parsed.
- Consumers accept `1.0.0` and `1.1.0` (`ir.SupportsVersion`); additive minor bumps do not break existing readers.
- Contract tests pin the schema (see testing strategy).

## 2. Top-level envelope

```json
{
  "schemaVersion": "1.0.0",
  "irId": "uuid",
  "source": { "type": "github|local", "location": "https://github.com/owner/repo", "commit": "sha (optional)" },
  "generatedAt": "RFC3339",
  "repository": { "metadata": {}, "tree": [...], "languages": [...], "frameworks": [...] },
  "components": [...],
  "dependencies": [...],
  "apiEndpoints": [...],
  "databaseIntegrations": [...],
  "messagingIntegrations": [...],
  "infrastructure": [...],
  "relationships": [...],
  "unsupported": [...]
}
```

## 3. Core primitives

### `Evidence`
Every claim may carry source evidence.
```json
{
  "file": "src/main/java/com/acme/OrderController.java",
  "lineStart": 12,
  "lineEnd": 34,
  "confidence": "high|medium|low",
  "method": "discovered|inferred|heuristic"
}
```
`confidence` is explicit; `method` tells whether the fact is a direct static parse (`discovered`) or a best-effort heuristic (`inferred`/`heuristic`). If absent, confidence defaults to `low`.

### `SourceRef`
```json
{ "file": "...", "lineStart": 1, "lineEnd": 2 }
```

## 4. Repository metadata

```json
{
  "name": "repo",
  "url": "https://github.com/owner/repo",
  "defaultBranch": "main",
  "commit": "sha",
  "filesTotal": 1234,
  "dirsTotal": 88,
  "bytesTotal": 12345678,
  "sizeState": "ok|paused_limits|truncated",
  "languages": [ { "name": "Go", "percentage": 72.0 } ],
  "frameworks": [ { "name": "Spring Boot", "confidence": "high" } ]
}
```

## 5. File tree

```json
{
  "path": "src/main/java/com/acme/OrderController.java",
  "type": "file|dir",
  "sizeBytes": 1200,
  "language": "Java",
  "symlink": false,
  "ignored": false
}
```
Nested under filesystemish nodes; `ignored` marks submodules/vendored dirs we skip (e.g. `node_modules`, `.git`, `dist`).

## 6. Components

A component is any identifiable unit (package, module, service, library).
```json
{
  "id": "comp:acme:order-service",
  "type": "service|module|package|library|deployment-unit|controller|entity",
  "name": "order-service",
  "language": "Java",
  "framework": "Spring Boot",
  "path": "services/order-service",
  "meta": { "package": "com.acme.order" },
  "sourceEvidence": [ Evidence ],
  "childIds": [],
  "confidence": "high|medium|low"
}
```

## 7. Dependencies & relationships

```json
{
  "id": "dep:1",
  "kind": "import|package|module|service-call|http-client|container-ref|deploys-to|uses-db|publishes|subscribes|api-route",
  "from": "comp:acme:order-service",
  "to": "comp:acme:payment-service",
  "detail": { "symbol": "PaymentClient", "protocol": "REST" },
  "sourceEvidence": [ Evidence ],
  "confidence": "high|medium|low"
}
```
`kind` drives graph edge styling/labelling. `relationships` is a superset view for querying (each relationship can also appear as a typed dependency).

## 8. API endpoints

```json
{
  "id": "api:1",
  "componentId": "comp:acme:order-service",
  "method": "GET",
  "path": "/api/orders/{id}",
  "handlerFile": ".../OrderController.java",
  "handlerLine": 24,
  "framework": "Spring Boot",
  "producer": true,
  "sourceEvidence": [ Evidence ],
  "confidence": "high|medium|low"
}
```

## 9. Database & messaging

```json
{
  "id": "db:1",
  "componentId": "comp:acme:order-service",
  "type": "sql|nosql|queue|pubsub",
  "provider": "postgresql|mysql|redis|kafka|rabbitmq|...",
  "hostHint": "localhost (redacted-if-secret)",
  "detail": { "engine": "postgres" },
  "sourceEvidence": [ Evidence ],
  "confidence": "high|medium|low"
}
```
Secrets (passwords, connection strings) are never stored in IR; only provider/engine and a sanitised host hint.

## 10. Infrastructure

```json
{
  "id": "infra:1",
  "type": "dockerfile|compose|k8s-*|helm|terraform|...",
  "path": "docker-compose.yml",
  "summary": { "services": ["api","db"], "images": ["postgres:15"] },
  "sourceEvidence": [ Evidence ],
  "confidence": "high|medium|low"
}
```
When an infra config references a component (e.g. compose service → container), we emit a relationship with kind `container-ref`/`deploys-to`.

## 11. Unsupported / unknown

The IR explicitly records what we could **not** establish:
```json
{
  "kind": "language|framework|component|dependency|endpoint|db|messaging|infra",
  "note": "Could not classify: unknown extension .xyz",
  "path": "src/foo.xyz",
  "reason": "unsupported_grammar|unknown_extension|parse_error|not_implemented|disabled"
}
```
The UI must show this honestly rather than fabricate.

## 12. Serialization & validation

- Canonical form: JSON (newline-delimited per artifact fragment in transit).
- Every service validates against the schema version; a schema mismatch is a hard failure.
- IR is immutable once produced for a given job (append-only revisions).

## 13. Evolution notes (aligned with InfraWise/ShipCheck)

- InfraWise adds deeper infra resources and cost hints under `infrastructure` (additive).
- ShipCheck adds `readiness`/`risk` facets as new component/relationship sub-objects (additive).
- Because additions are additive, existing modules keep working unchanged; no major rewrite.
