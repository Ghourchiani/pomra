# Pomra v0.1 — delivery snapshot

> **Maintainer archive** of what shipped in the first public cut.  
> Users: [`../README.md`](../README.md) · [`GETTING_STARTED.md`](GETTING_STARTED.md) · [`TUTORIAL.md`](TUTORIAL.md).

**Date:** 2026-11-30 · Repo: [BTF-Kabir-2020/pomra](https://github.com/BTF-Kabir-2020/pomra)

## Shipped

| Piece | Notes |
|-------|-------|
| CLI | `demo` `scan` `sign` `verify` `providers` `adapters` `wow` `init` · report/diff/suite/lock |
| Live scan | `--webhook-url` `--witness-url` `--secret` + `--assertion-file` |
| Scenarios | forged · replay_after_success · duplicate_initial · concurrent · amount_tamper |
| Witnesses | instrumentation · http_json · grpc · sql · graphql · kafka/rabbit snapshot · redis_observe |
| Platforms | Linux · Windows · Docker · K8s (`PLATFORM.md`) |
| Rust engine | parse / canonicalize / sign / verify |
| SDKs | `sdk/python` · `sdk/js` |
| CI | `.github/workflows/ci.yml` (go / go-windows / rust / python / js) |

## Verify

```bash
make test && make build
./bin/pomra wow          # expect exit 2
./bin/pomra adapters
```

## Not in v0.1 (honest)
- Stripe / Zarinpal / IDPay / NextPay as Complete adapters
- Embedded brokers / hosted SaaS
- Homebrew tap / npm CLI package

## Exit codes
`0` PASS · `1` config · `2` FAIL · `3` INCONCLUSIVE
