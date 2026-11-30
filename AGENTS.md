# AGENTS.md — Pomra (`/root/pomra`)

Payment Security Testing CLI. Not a gateway. Not SaaS.

## Docs (read first)
- Hub: `docs/INDEX.md`
- Truth: `docs/STATUS.md` · Spec: `docs/SPEC_v0.1.md` · Security: `docs/SECURITY_CONTROLS.md`
- FA landing: `README.fa.md` · FA hub: `docs/fa/README.md` · extras: `docs/GETTING_STARTED.md`

## Stack
- Go core/CLI (`cmd/`, `internal/`)
- Rust security engine (`crates/pomra-crypto`)
- Python + JS authoring (`sdk/`)
- Optional witnesses only — no mandatory Redis/Kafka/DB

## Do
- Prefer Evidence → Verdict; missing evidence = INCONCLUSIVE
- Extend via adapters; keep Core free of broker deps
- Validate inputs via `internal/validate`
- Update EN **and** FA docs + `docs/INDEX.md` when changing CLI UX
- Update STATUS when changing Validated rows

## Don't
- Claim Stripe/Zarinpal/Binance Complete without Validated adapters+tests
- Use `internal/fire` or `internal/outcome` for new features (legacy)
- Embed Kafka/Rabbit/Redis/Postgres inside Core

## Verify
```bash
make test && make build
./bin/pomra wow    # exit 2 expected
```
