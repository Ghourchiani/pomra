# Pomra v0.1 Specification

Status: **ACCEPTED** (aligned with `docs/STATUS.md`)  
Audience: maintainers / reviewers

## 1. Product claim

### Allowed
> Pomra runs controlled security scenarios against a payment callback/webhook handler and reports whether specific behaviors hold under those scenarios.

### Forbidden marketing
- “Proves your payment system is secure”
- “Replaces PSP / PCI audit”
- “Finds all double-spend bugs”
- Claiming Stripe/Zarinpal/IDPay Complete without dedicated adapters+tests

## 2. Behaviors under test (v0.1)

| ID | Behavior | PASS | FAIL |
|----|----------|------|------|
| SIG | Signature validation | Forged rejected; no credit | Forged accepted / credit created |
| RPL | Replay protection | Replay → no extra credit | Extra credit |
| IDM | Idempotency under concurrency | N deliveries → one credit | >1 credit |
| AMT | Amount integrity | Tampered amount rejected or authoritative amount used | Tampered amount credited |

VRF (verify_api Iran adapters) and ATM (atomicity) → post-v0.1 / partial coverage only.

## 3. CLI surface

```bash
pomra providers
pomra adapters
pomra sign|verify --provider generic|stripe --secret S --body B …
pomra scan --scenario forged|replay_after_success|duplicate_initial|concurrent|amount_tamper
              [--behavior …] [--assertion-file PATH]
              [--webhook-url URL --witness-url URL --secret S]   # live
pomra demo
```

Exit: `0` PASS · `1` tool/config · `2` FAIL · `3` INCONCLUSIVE (no FAIL).

Legacy `internal/fire` is not the primary UX.

## 4. Evidence pipeline

`Subject → Stimulus → Observation(Witness) → Assertion → Verdict`

- Instrumentation ledger for offline demos
- Live: webhook stimulus + optional witnesses (`http_json`, `sql`, `graphql`, kafka/rabbit HTTP snapshot, `redis_observe`)

Missing/unavailable evidence → **INCONCLUSIVE**, never PASS.

## 5. Artifacts

| Schema | Role |
|--------|------|
| `pomra.assertion.v0.1` | Scenario expectation (SDK/CLI) |
| `pomra.evidence.v0.1` | Collected snapshots + derived deltas |
| Report JSON | Suite overall + per-scenario verdicts |

## 6. Providers

| ID | v0.1 |
|----|------|
| `generic` | Complete HMAC (`{ts}.{body}`) |
| `stripe` | Sign/verify helper only (not full adapter suite) |
| Iran PSPs | Optional verify_api scenarios (zarinpal/idpay/nextpay family) — not Complete / not partnership |

## 7. Languages

| Layer | Language |
|-------|----------|
| Core / CLI / Witness / Scenarios | Go |
| Parse / canonicalize / HMAC engine | Rust |
| Assertion authoring | Python + JS |

Customers keep their stack (Node, WordPress, Laravel, …); they expose webhook + witness JSON.
