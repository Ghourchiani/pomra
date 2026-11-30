# Contributing

Docs hub: [`docs/INDEX.md`](docs/INDEX.md).

## Dev setup
```bash
make test && make build
make rest-test && make sim    # HTTP contracts + realistic gate
./bin/pomra doctor
```

Go · Rust (`crates/pomra-crypto`) · Python SDK (`sdk/python`) · optional `packs/iran`.

## Rules
1. **Nothing mandatory** outside the binary — new brokers/DBs stay optional adapters.
2. New providers: `internal/provider` + tests; never mark Complete without Validated tests (`docs/STATUS.md`).
3. Crypto changes: `internal/cryptoalg` + tests; HMAC golden vectors in `testdata/golden/` when touching generic HMAC; update [`docs/CRYPTO.md`](docs/CRYPTO.md) (+ FA stub).
4. Validation/security changes: extend `internal/validate` + tests; update `docs/SECURITY_CONTROLS.md`.
5. HTTP contract changes (webhook/witness shapes): update [`docs/openapi/`](docs/openapi/), Postman under [`docs/postman/`](docs/postman/), and [`docs/API_DOCS.md`](docs/API_DOCS.md); keep `make rest-test` green.
6. No real secrets in fixtures.
7. Docs: update EN + FA when changing CLI UX (`docs/CLI.md`, `docs/fa/CLI.md`, `docs/INDEX.md`).
8. Prefer small PRs with `make test` (+ `rest-test` / `sim` when touching HTTP or crypto) green.

## Commit style
Conventional Commits: `feat:`, `fix:`, `docs:`, `test:`, `security:`.

## Release
See [`docs/RELEASE.md`](docs/RELEASE.md). Tag `v*` triggers `.github/workflows/release.yml`.  
Do not publish npm/PyPI for the CLI — binaries + Docker only for v0.1.
