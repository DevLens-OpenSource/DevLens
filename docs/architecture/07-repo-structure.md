# DevLens — Repository Folder Structure

```
devlense/
├─ README.md
├─ LICENSE
├─ docs/
│   ├─ architecture/            # this design family (Phase 1 deliverables)
│   ├─ openapi/                # per-service OpenAPI specs
│   ├─ guides/                 # install, compose, CLI, AI config, contribution
│   ├─ security/               # security policy, advisory process
│   ├─ examples/               # example reports (JSON/MD)
│   └─ releases/               # release notes
├─ build/
│   ├─ docker/                 # per-service Dockerfiles
│   ├─ compose/                # docker-compose.yml, overrides
│   └─ scripts/                # build, lint, test, seed-fixtures
├─ shared/
│   ├─ contracts/             # protobuf-free JSON schema of IR, envelopes, errors
│   ├─ golang/               # shared Go libraries (http, logging, cfg, ids, errors)
│   └─ frontend/             # shared TS types generated from contracts
├─ services/
│   ├─ gateway/
│   ├─ repository/
│   ├─ orchestrator/
│   ├─ code-analysis/
│   ├─ graph/
│   ├─ report/
│   └─ ai/
│       ├─ adapters/          # anthropic, openai-compat, gemini, local
│       └─ config/
├─ frontend/
│   ├─ app/                  # React + TS application
│   ├─ src/
│   ├─ components/
│   ├─ views/                # repository, component, api, data views
│   ├─ lib/graph/           # React Flow / XYFlow wiring
│   ├─ api/                 # typed API client (generated)
│   └─ tests/
├─ internal/
│   ├─ ir/                  # IR Go types + validation
│   ├─ adapters/            # language/framework adapters (languages, frameworks, inference)
│   ├─ fixtures/            # representative test repos, fabricated to spec
│   └─ testutil/
├─ cli/                    # future DevLens CLI
├─ deploy/                  # production manifests (later)
├─ Makefile
└─ .github/
    ├─ workflows/          # CI: build, lint, unit, integration, contract, e2e
    └─ dependabot.yml
```

## Rationale

- **services/** each map 1:1 to the responsibility matrix; a service is independently buildable/testable/deployable.
- **shared/** holds only **contracts and generic utilities**, never business logic; prevents cross-service spaghetti.
- **internal/ir** is the one place the IR schema lives in Go; all services import it (or validate against the JSON schema).
- **internal/adapters** is where language/framework parsing plug-ins live; adding a language is adding an adapter, not touching the service core.
- **frontend/** consumes typed clients generated from the OpenAPI/IR contracts, so it never reconstructs architecture from raw source.
- **fixtures** mirror the required test matrix (Java/Spring monolith, microservices, Node, Python, compose, k8s).
