# Contributing to DevLens

DevLens is designed to be extended by the community. This guide describes the extension points for InfraWise and how to add new providers, parsers, pricing sources, and optimization rules.

## Project layout

```
services/
  shared/          # IR, errors, httpx, logging, redact, db, crypto
  repository/      # acquire + scan (URL allowlist, local-path opt-in)
  codeanalysis/    # language + infrastructure analyzers (produces IR)
  orchestrator/    # job pipeline (acquire -> discover -> graph -> report -> infrawise)
  graph/           # RepoMap graph builder
  report/          # markdown/json report
  ai/              # optional AI (provider-independent, disabled by default)
  infrawise/       # infrastructure intelligence (recommend/pricing/optimize)
  gateway/         # reverse proxy, rate limit, CORS, correlation propagation
frontend/
  src/components/infrawise/   # InfraWise views
```

## Extending InfraWise

### Add a new cloud provider adapter

1. Create `services/infrawise/pricing/<provider>.go` implementing the `pricing.Adapter` interface (`Name`, `Price`, `CatalogMeta`).
2. Add a versioned pricing dataset at `services/infrawise/pricing/data/<provider>.json` with `provider`, `source`, `version`, `lastUpdated`, `disclaimer`, and per-region prices. **Never fabricate prices**; clearly label as sample/illustrative and cite the source.
3. Register the adapter in `pricing.NewEngine()`.
4. Add unit tests under `pricing/` for the new provider.

### Add a new infrastructure parser

1. Add a new analyzer in `services/codeanalysis/analyzers/` that implements the `Analyzers.Analyzer` interface.
2. Populate `Result.InfraResources` with `ir.InfraResource` entries carrying source evidence.
3. Register via `Register(...)` in `init()`.
4. Add tests with representative fixtures. Never invent a resource without evidence.

### Add an optimization rule

1. Add a rule in `services/infrawise/optimize/engine.go`.
2. Only produce an optimization when it is evidence-based and technically justified.
3. Estimate savings only when pricing data is available; otherwise leave `PotentialSavings` nil.
4. Add unit tests.

### Add an architecture recommendation archetype

1. Edit `services/infrawise/recommend/engine.go`.
2. Keep the engine deterministic and evidence-based.
3. Do not recommend Kubernetes (or other complex infrastructure) automatically without workload justification.
4. Add unit tests.

## API contracts

- `docs/openapi/gateway.yaml` — public gateway API.
- `docs/openapi/infrawise.yaml` — InfraWise API.
- Keep both in sync with implementation changes. Contract tests validate the envelope shape.

## Testing

- Go unit tests: `go test ./services/...` (run per-service).
- Frontend text: `cd frontend && npm test`.
- End-to-end: `scripts/e2e.sh <repo-url>` against a running compose stack.
- Security tests: verify no exec, no secret leakage, path containment.

## Security

- Repository files are untrusted input: never execute them.
- InfraWise is read-only: it analyzes/recommends, never provisions.
- Env references are stored as names only; secrets are never persisted.
- Never commit real credentials or API keys.
