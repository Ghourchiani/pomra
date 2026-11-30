# Security Policy

## What Pomra is trusted for
- Generating / verifying **test** signatures locally (generic, stripe, standard_webhooks, binance_pay HMAC helpers, …)
- Sending synthetic webhooks only to **URLs you pass**
- Observing **read-only** witnesses you configure
- Validating inputs (refs, SSRF-ish URL policy, SQL SELECT-only, GraphQL read-only)

## What Pomra is NOT
- A production payment processor or wallet
- A secret manager
- A guarantee that your SUT is secure — it **tests** behaviors under scenarios
- Safe to aim at production without staging discipline

## Hardening (implemented)
| Control | Status |
|---------|--------|
| No telemetry | yes |
| Secrets not printed by default | yes — avoid echoing `--secret` |
| Constant-time HMAC compare (Go `hmac.Equal` + Rust) | yes |
| Assertion / CLI validation | yes — `internal/validate` |
| SSRF guards on live/alert URLs | yes — see `docs/SECURITY_CONTROLS.md` |
| SQL UNION / multi-statement blocked | yes |
| GraphQL mutations blocked | yes |

## Reporting
Private advisory on the repo (when public), or email **pouya@pouyagh.ir**, or [ghourchiani.ir/contact](https://ghourchiani.ir/contact).  
Include: version, command, redacted config, expected vs actual.  
Community / non-security help: [`docs/SUPPORT.md`](docs/SUPPORT.md).

## Secrets hygiene
Never commit real `whsec_` / PSP keys. Use fixtures + `--allow-weak-secret` only in tests. Rotate anything pasted into shell history.

## Optional crypto surface
Signing/encryption algs (`--alg`, `encrypt`/`decrypt`) are **opt-in** — plaintext is valid.  
Never use `--allow-weak-key` outside local demos. Details: [`docs/CRYPTO.md`](docs/CRYPTO.md).
