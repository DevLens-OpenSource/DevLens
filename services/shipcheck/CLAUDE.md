# ShipCheck service

## Environment (Windows)

- Go is installed at `C:\Program Files\Go\bin\go.exe` and also extracted at
  `C:\Users\Brajmohan\go-sdk\go\bin\go.exe`.
- Windows Application Control blocks test binaries written to the default temp
  dir (`C:\Users\BRAJMO~1\AppData\Local\Temp\go-build...`). To run tests,
  set `GOTMPDIR` to a writable non-temp location:

  ```bash
  export PATH="/c/Program Files/Go/bin:$PATH"
  export GOTMPDIR=/c/Users/Brajmohan/devlens-gotmp
  go test ./...
  ```

## Places

- `findings/` — finding model, severity/confidence semantics.
- `rules/` — the deterministic rule engine + per-category rules packages.
- `deps/` — dependency vulnerability adapter + bundled versioned advisory
  dataset (`deps/data/advisories.json`).
- `assessment/` — category statuses + weighted readiness score.
- `report/` — JSON/Markdown/SARIF export.
- `api.go`, `main.go`, `pg_store.go` — HTTP API, persistence, readiness.
