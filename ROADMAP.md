# Roadmap

Truth: [`docs/STATUS.md`](docs/STATUS.md).

## Done (v0.1)
- [x] Product definition + locked architecture
- [x] Evidence / Verdict / exit 0/1/2/3
- [x] Instrumentation scenarios + Go tests
- [x] Live scan: webhook + http_json e2e
- [x] `--assertion-file` + example JSON pack
- [x] Witness: http_json, sql, graphql, kafka/rabbit HTTP snapshot, redis RESP GET, **gRPC-JSON**
- [x] Stimulus: webhook, **api**, **kafka publish bridge**
- [x] Rust engine + golden + fuzz-like corpus + cargo-fuzz scaffold
- [x] Python SDK (`pyproject.toml`) + JS SDK
- [x] mock-sut + WooCommerce notes + customer examples
- [x] CI: go + rust + python + js
- [x] SPEC synced to STATUS; fire/outcome marked legacy
- [x] Optional-first catalog — **planned = 0**
- [x] Platform: Linux, Windows (`build.ps1`), Docker Compose, `make cross`
- [x] Media kit + human voice

## Done (org pack — still v0.1 local)
- [x] `pomra report summarize` compliance card
- [x] `pomra diff` report regression
- [x] `--suite-file` named multi-assertion suites
- [x] `--lock lab|prod` safety rails
- [x] GitLab/Jenkins CI examples + richer `pomra init` Action
- [x] Optional PSP fixture packs (honest — not Complete)

## Next (post-v0.1)
- [ ] cargo-fuzz on nightly CI
- [ ] Public `go install` module path / release binaries on GitHub Releases
- [ ] Deeper Stripe suite beyond sign/verify helper (still not a Stripe product)
- [ ] Optional real Redis service in CI (fake RESP e2e already ships)
- [ ] Public repo upload / Social preview / live ghourchiani (human ops)

## Will not do in Core
- Embed Kafka/Rabbit/Redis/Postgres inside Pomra
- Require customers to rewrite storefronts in Go/Rust/Python
- Claim Binance/PayPal/Iran PSP “Complete” partnership
