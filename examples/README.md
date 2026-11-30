# Examples

| Path | What |
|------|------|
| `mock-sut/` | Tiny Go webhook + witness (default `:17913` `/pomra/*`) |
| `scenarios/*.json` | Assertion files for `--assertion-file` |
| `suites/*.json` | Named multi-assertion suites (`--suite-file`) |
| `config/` | `full.optional.json` · `lab.json` · `prod.json` |
| `fixtures/` | Optional PSP sample packs (**not** Complete) |
| `ci/` | GitLab CI + Jenkinsfile drop-ins |
| `targets/` | Multi-domain/IP fleet JSON |
| `node-express/witness-handler.js` | Express witness sketch |
| `wordpress/pomra-witness.php` | WP REST witness sketch |
| `github-action/pomra.yml` | CI workflow sketch |

## Quick org flow

```bash
pomra scan --suite-file examples/suites/ci-core.suite.json --format json > report.json
pomra report summarize --file report.json --format md
pomra diff --a baseline.json --b report.json
pomra scan --lock lab …    # local
pomra scan --lock prod …   # https rails
```

## HTTP contracts

- OpenAPI: [`../docs/openapi/pomra-http.v0.1.yaml`](../docs/openapi/pomra-http.v0.1.yaml)
- Postman: [`../docs/postman/`](../docs/postman/)
- Hub: [`../docs/API_DOCS.md`](../docs/API_DOCS.md) · Endpoints: [`../docs/ENDPOINTS.md`](../docs/ENDPOINTS.md) · Org: [`../docs/ORG.md`](../docs/ORG.md)

```bash
make rest-test           # ephemeral free port
make sim
```

See [`mock-sut/README.md`](mock-sut/README.md).
