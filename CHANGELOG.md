# Changelog

## [0.1.0] — 2026-11-30

First public cut of **Pomra** — local Evidence→Verdict CLI for payment webhooks.

### Added
- CLI: `explain` · `doctor` · `demo` · `wow` · `scan` · `sign` · `verify` · `init` · `providers` · `adapters` · `capabilities`
- Optional crypto catalog (`pomra crypto list`): `none` · HMAC-SHA256/512/1 · Ed25519 · RSA-SHA256 · AES-256-GCM (`encrypt`/`decrypt`); plaintext remains valid — see `docs/CRYPTO.md`
- Verdicts PASS / FAIL / INCONCLUSIVE with exit `0 / 1 / 2 / 3` (missing evidence ≠ PASS)
- Scenarios: forged, replay, duplicate, concurrent, amount, Iran `verify_api_*`
- Optional witnesses: http_json · sql · graphql · grpc · kafka/rabbit observe · redis
- Optional stimuli: webhook · api · kafka publish bridge
- Optional providers/dialects: stripe · standard_webhooks · paypal · binance_pay · zarinpal/idpay/nextpay helpers
- Pomra Score + terminal scoreboard + HTML/SARIF export
- Platforms: Linux · macOS (darwin amd64/arm64) · Windows (CMD+PS) · Docker · Kubernetes manifests
- Rust crypto engine + fuzz unit corpus + cargo-fuzz scaffold
- Python + JS authoring SDKs (in-repo)
- Media kit + copy pack + release workflow
- Docs EN/FA · SUPPORT_MATRIX honesty · BRAND_VOICE (no CTO claims)

### Explicit non-goals (v0.1)
- Not a payment gateway / SaaS / PSP partnership product
- No mandatory Kafka/Redis/DB
- No npm/PyPI/Homebrew tap publish required to use the CLI
