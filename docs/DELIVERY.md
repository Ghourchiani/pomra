# Pomra v0.1 — Delivery Package

**Date:** 2026-11-30  
**Path:** `/root/pomra`  
**Backup:** `/root/backups/pomra-pre-impl-20261130T055944Z.tgz`  
**Docs hub:** [`INDEX.md`](INDEX.md) · Tutorial: [`TUTORIAL.md`](TUTORIAL.md) · Getting started: [`GETTING_STARTED.md`](GETTING_STARTED.md) · FA: [`../README.fa.md`](../README.fa.md)

## Shipped

| Piece | Path |
|-------|------|
| CLI | `bin/pomra` (`demo` `scan` `sign` `verify` `providers` `adapters`) |
| Live scan | `--webhook-url` `--witness-url` `--secret` + `--assertion-file` |
| Scenarios | forged · replay_after_success · duplicate_initial · concurrent · amount_tamper |
| Witnesses | instrumentation · http_json · grpc · sql · graphql · kafka/rabbit HTTP snapshot · redis_observe |
| Stimuli | webhook · api · kafka publish bridge |
| Platforms | Linux · Windows · Docker (`docs/PLATFORM.md`) |
| Rust engine | parse / canonicalize / sign / verify + golden + fuzz corpus |
| SDKs | `sdk/python` (pyproject) · `sdk/js` |
| Examples | mock-sut · node-express · wordpress · scenarios JSON · Woo notes |
| CI | `.github/workflows/ci.yml` (go/rust/python/js) |

## Verify

```bash
make test && make build
./bin/pomra demo          # expect exit 2
./bin/pomra adapters
./bin/pomra scan --assertion-file examples/scenarios/forged.example.json
```

## Not in v0.1 (honest)
- Stripe / Zarinpal / IDPay / NextPay as Complete adapters
- gRPC witness; embedded brokers
- Public Homebrew / published module path
- Hosted SaaS

## Exit codes
| Code | Meaning |
|------|---------|
| 0 | PASS |
| 1 | tool/config |
| 2 | FAIL |
| 3 | INCONCLUSIVE |
