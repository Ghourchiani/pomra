# Providers

Run `pomra providers` for live status.

| ID | Kind | Status | Notes |
|----|------|--------|-------|
| `generic` | signed_webhook | **complete** | `{ts}.{body}` HMAC-SHA256 hex |
| `stripe` | signed_webhook | optional | Stripe-Signature helper |
| `standard_webhooks` | signed_webhook | optional | `v1,` base64 dialect |
| `paypal` | signed_webhook | optional | CRC32 message string; RSA cert by integrator |
| `binance_pay` | signed_webhook | optional | HMAC-SHA512 payload; RSA webhook by integrator |
| `zarinpal` | verify_api | optional | simulate + `verify_api_*` scenarios |
| `idpay` | verify_api | optional | same family |
| `nextpay` | verify_api | optional | same family |

Algorithm catalog (sign/encrypt, independent of provider id): [`CRYPTO.md`](CRYPTO.md) · `pomra crypto list`.

Honesty: [SUPPORT_MATRIX.md](SUPPORT_MATRIX.md).  
Not a certified Binance/PayPal/Zarinpal vendor product.
