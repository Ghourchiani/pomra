# Pomra — Project Status (source of truth)

Last updated: 2026-11-30 (completeness sync — docs EN/FA + crypto/API gates)
Backup: `/root/backups/pomra-pre-impl-20261130T055944Z.tgz`  
Git: local repo on `master`

## What this product is
**Payment Security Testing CLI** — named scenarios → Evidence via Witness → **PASS / FAIL / INCONCLUSIVE** → exit `0/1/2/3`.

Not a payment gateway. Not a job queue. Not hosted SaaS.

## Locked architecture
| Area | Decision |
|------|----------|
| Languages | Go core · Rust security engine · Python + JS authoring |
| Infra | No mandatory Redis/Kafka/Rabbit/DB |
| Extensibility | Optional Witness/Stimulus adapters |
| Artifact | JSON (`pomra.*.v0.1`) |
| Provider Complete | `generic` HMAC only |
| Verdicts | missing evidence ≠ PASS |

## Capability matrix

| Capability | Implemented | Validated | Release-Ready |
|------------|-------------|-----------|---------------|
| CLI `demo` / `scan` / `sign` / `verify` / `providers` / `adapters` | yes | yes | yes (v0.1) |
| `--assertion-file` load | yes | yes | yes |
| Live `scan` webhook + `http_json` | yes | yes (Go e2e) | yes |
| Evidence + Derived deltas | yes | yes | yes |
| Verdict + exit 0/1/2/3 | yes | yes | yes |
| Panic / hard-error containment | yes | `internal/safe` + runner/CLI recover tests | yes |
| Multi-domain/IP fleet scan + K8s/Docker parallel | yes | `--targets-file` · `job-scan-fleet*.yaml` · `docker-compose.fleet.yml` | yes (opt-in) |
| Quiet lab ports/paths + full endpoint override | yes | default `:17913` `/pomra/*` · `docs/ENDPOINTS.md` | yes |
| Optional load balancer lab | yes | `docker-compose.lb.yml` · `deploy/lb/nginx.conf` | yes (opt-in) |
| Unix socket live dial | yes | `--unix-socket` / `POMRA_UNIX_SOCKET` | yes (opt-in) |
| Compliance card `report summarize` | yes | text/md/json | yes (opt-in) |
| Report `diff` regression | yes | `pomra diff --a/--b` | yes (opt-in) |
| Named assertion suites | yes | `--suite-file` · `pomra.suite.v0.1` | yes (opt-in) |
| Locks lab/prod | yes | `--lock lab\|prod` | yes (opt-in) |
| CI templates GH/GitLab/Jenkins | yes | `pomra init` · `examples/ci/` | yes (opt-in) |
| PSP fixture packs (not Complete) | yes | `examples/fixtures/` | yes (opt-in) |
| Scenarios forged/replay/dup/concurrent/amount | yes | yes | yes |
| Witness instrumentation | yes | yes | yes |
| Witness http_json | yes | yes | yes |
| Witness sql SELECT-only | yes | yes (sqlite) | yes (optional) |
| Witness graphql | yes | yes | yes (optional) |
| Witness kafka/rabbit observe (HTTP snapshot) | yes | yes | yes (optional) |
| Witness redis_observe (RESP GET) | yes | yes (fake RESP e2e) | yes (optional) |
| Stimulus webhook HTTP | yes | yes | yes |
| Stimulus api (REST) | yes | yes | yes (optional) |
| Stimulus kafka publish bridge | yes | yes | yes (optional) |
| Witness gRPC-JSON gateway | yes | yes | yes (optional) |
| Rust parse/canonicalize/sign/verify + golden | yes | cargo test | yes |
| Rust fuzz-like corpus + cargo-fuzz scaffold (`fuzz/Cargo.toml`) | yes | unit (+ optional nightly fuzz) | yes |
| Python authoring SDK + pyproject | yes | pytest | yes |
| JS authoring SDK | yes | `node --check` | yes (authoring; npm publish later) |
| mock-sut example | yes | manual/`make live-demo` | yes |
| WooCommerce notes + WP witness example | yes | doc/example | yes (optional) |
| Stripe/Zarinpal/IDPay/NextPay dialect helpers | yes | unit | yes (optional; not PSP Complete) |
| Linux / macOS (darwin amd64+arm64) / Windows CMD+PS / Docker / Kubernetes / cross builds | yes | build scripts + deploy/kubernetes + release artifacts | yes |
| Brand Pomra (coined) | yes | docs/BRAND_NAME.md | yes |
| Planned catalog entries | **none** | doctor planned=0 | yes |
| Capability catalog + `doctor` (nothing mandatory) | yes | yes | yes |
| Export SARIF / HTML (optional) | yes | yes | yes |
| Provider standard_webhooks + PayPal CRC + Binance Pay HMAC | yes | yes | optional |
| Iran verify_api scenarios (zarinpal/idpay/nextpay family) | yes | yes | optional |
| FA quickstart + `--lang fa` | yes | yes | yes |
| `explain` 1s/3s + role docs (admin/dev/user) | yes | yes | yes |
| Optional structured log + alert webhook | yes | yes | yes |
| Full optional config example | yes | doc | yes |
| Pomra Score + terminal scoreboard | yes | yes | yes (viral hook) |
| Shareable HTML score page | yes | yes | yes |
| `pomra init` + GH Action template | yes | yes | yes |
| `pomra wow` first-impression alias | yes | yes | yes |
| Input validation + SSRF/SQL UNION/GQL mutation guards | yes | yes | yes |
| Assertion JSON Schema patterns (refs/currency/enums) | yes | schema | yes |
| Support matrix (honest Binance/PayPal) | yes | doc | yes |
| API contract doc | yes | doc | yes |
| Homebrew Formula draft | yes | `packaging/homebrew/pomra.rb` | draft only (tap publish later) |
| GitHub Release workflow (multi-OS + SHA256) | yes | workflow file | yes (needs public repo + tag) |
| Issue/PR templates · CoC | yes | files | yes |
| Optional crypto algs (none/HMAC/Ed25519/RSA/AES-GCM) | yes | `internal/cryptoalg` + CLI | yes (opt-in; plaintext OK) |
| OpenAPI 3 + Postman collection + REST contract tests | yes | `docs/openapi` · `docs/postman` · `make rest-test` | yes |
| Net policy (allow/deny/ignore/unlock + scheme + TLS) | yes | `pomra policy` · `--url-scheme` · `docs/NETWORK.md` | yes (opt-in) |
| Scan/demo history JSONL | yes | `pomra history` · `--history-file` | yes (opt-in) |
| Upload/release human guide | yes | `docs/UPLOAD_GUIDE.md` | yes |
| CHANGELOG v0.1.0 | yes | `CHANGELOG.md` | yes |
| npm / PyPI / crates.io publish | deferred | local sdk/ | not a v0.1 blocker |
| Media launch pack (carousel + shorts + mid) | yes | on disk | yes |
| ghourchiani.ir blog/projects drafts | yes | `docs/site-drafts/` | paste when publishing site |

## Legacy (do not extend)
| Path | Role |
|------|------|
| `internal/fire` | Prototype HTTP fire |
| `internal/outcome` | Prototype shell delta |
| `packs/iran` | Early sketches |

## Build & test
```bash
cd /root/pomra
make test && make build
./bin/pomra demo          # exit 2 expected
./bin/pomra adapters
./bin/pomra scan --assertion-file examples/scenarios/forged.example.json
# live: terminal A → make mock-sut ; terminal B → make live-demo
```

## Honesty rule
Market only **Validated** rows. Iran PSP / Stripe = not Complete.
