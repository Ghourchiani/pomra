# Contributing

Docs hub: [`docs/INDEX.md`](docs/INDEX.md).

## Dev setup
```bash
make test
make build
./bin/pomra doctor
```

Go · Rust (`crates/pomra-crypto`) · Python SDK (`sdk/python`) · optional `packs/iran`.

## Rules
1. **Nothing mandatory** outside the binary — new brokers/DBs stay optional adapters.
2. New providers: `internal/provider` + tests; never mark Complete without Validated tests (`docs/STATUS.md`).
3. Crypto changes: matching Go + Rust golden vectors in `testdata/golden/`.
4. Validation/security changes: extend `internal/validate` + tests; update `docs/SECURITY_CONTROLS.md`.
5. No real secrets in fixtures.
6. Docs: update EN + FA when changing CLI UX (`docs/CLI.md`, `docs/fa/CLI.md`, `docs/INDEX.md`).
7. Prefer small PRs with `make test` green.

## Commit style
Conventional Commits: `feat:`, `fix:`, `docs:`, `test:`, `security:`.

## Release
See [`docs/RELEASE.md`](docs/RELEASE.md). Tag `v*` triggers `.github/workflows/release.yml`.  
Do not publish npm/PyPI for the CLI — binaries + Docker only for v0.1.
