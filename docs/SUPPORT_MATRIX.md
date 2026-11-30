# Gateway / Exchange Support Matrix (honest)

**Question:** Can Binance / PayPal / all Iranian gateways use us today?  
**Short answer:** As a **security testing CLI against YOUR webhook/callback handler** — yes in pattern. As a **drop-in certified integration for Binance Corp** — **no**.

| Provider | Kind | What ships today | Comfort for end-users of *your* shop | Ready to pitch to that company? |
|----------|------|------------------|--------------------------------------|----------------------------------|
| `generic` | HMAC webhook | Complete sign/verify + scenarios | High — default path | N/A |
| `stripe` | HMAC Stripe-Signature | Optional sign/verify helper | High if you use Stripe webhooks | Not a Stripe partnership product |
| `standard_webhooks` | HMAC | Optional dialect | High | Community standard |
| `paypal` | CRC32 message + RSA by you | Message helpers; cert RSA is yours | Medium — you wire PEM | No (not PayPal-certified) |
| `binance_pay` | HMAC-SHA512 payload + RSA layout | Payload/HMAC helpers; RSA cert path yours | Medium — merchant wiring | **No for Binance Corp procurement** |
| `zarinpal` | verify_api | Simulate verify + skip/ok scenarios | High for Iranian shops testing handlers | No partnership claim |
| `idpay` | verify_api | Same family helpers/scenarios | High for test handlers | No |
| `nextpay` | verify_api | Same family | High for test handlers | No |

## Who is comfortable?

| Actor | Experience |
|-------|------------|
| Your engineers | Good — one CLI, optional flags, `doctor`, FA+EN docs |
| Your shoppers / traders | **Unaffected** — Pomra never sits in the checkout path |
| Binance/PayPal security team buying a tool | Need vendor review, SLA, SOC2, dedicated adapters+sandbox e2e — **not v0.1** |

## Design guarantee
- Enabling Binance/Zarinpal/Kafka **never forces** others to install those stacks.
- End-users of merchants are not annoyed: scans run in CI/staging, not on every payment UX.

## Crypto posture (optional)
See [`CRYPTO.md`](CRYPTO.md). Plaintext + HMAC-SHA256 remains the default comfort path.  
AES-256-GCM · Ed25519 · RSA-SHA256 · HMAC-SHA512/SHA1 are **opt-in** (`pomra crypto list`).  
Having encryption available does **not** make encryption mandatory for any user.

## Gaps still honest
- No live sandbox e2e against Binance/PayPal/Zarinpal production APIs in CI
- No RSA cert auto-fetch / CA auto-pin bundled as Complete
- No commercial support contract
- No proprietary PSP cipher suites beyond the catalog (extend optionally, never Core)
