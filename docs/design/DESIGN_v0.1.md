# Pomra v0.1 Design Defaults (FINALIZED)

Chosen under full implementation authorization. No TBD.

## Schema versions
| Artifact | ID |
|----------|-----|
| Assertion | `pomra.assertion.v0.1` |
| Evidence | `pomra.evidence.v0.1` |
| Report | `pomra.report.v0.1` |

Compatibility: same major `v0.1` only; unknown fields ignored by Go; missing required → tool error exit 1.

## Identity scope
Required: `provider`, `merchant_ref`, `payment_ref`. Optional: `account_ref`, `event_id`.  
Unambiguous resolve failure → INCONCLUSIVE.

## Polling defaults
| Key | Default |
|-----|---------|
| `poll_interval_ms` | 50 |
| `max_wait_ms` | 2000 |
| `stable_required_reads` | 2 |

## Completion
Signals (any one sufficient when configured):
1. instrumentation `processing_complete=true` for subject
2. http_json field `$.completion.complete == true`
3. explicit scenario flag `require_completion=false` only for tests that don't need it

Without completion: zero credits after max_wait → **INCONCLUSIVE** (not FAIL).

## Exit codes
0 all PASS · 1 fatal tool/config · 2 any FAIL · 3 no FAIL but any INCONCLUSIVE · FAIL+INCONCLUSIVE → 2

## Adapters order
instrumentation → http_json → sql (sql SELECT-only). Shell verify-cmd removed from happy path.

## Rust ↔ Go
Transport: **subprocess CLI** `pomra-crypto` for optional `--crypto rust`; default scan uses Go HMAC for orchestration speed; **golden vectors** in `testdata/golden/hmac_v1.json` are source of truth for both. Rust owns envelope strict parse + canonicalize + verify + fuzz.

## Python
Package `pomra` authors assertion JSON only; Go executes.

## Provider Complete
Only `generic` is **Complete**. Stripe / Standard Webhooks / PayPal / Binance Pay / Iran verify_api family ship as **optional dialect helpers** (not PSP partnerships).
