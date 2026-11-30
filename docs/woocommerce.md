# WooCommerce / WordPress witness notes

Pomra does **not** require a PHP SDK. Use the same CLI + HMAC webhook + HTTP JSON witness.

## Minimal mapping

| Woo / WP concept | Pomra field |
|------------------|----------------|
| order ID / transaction id | `subject.payment_ref` |
| blog / site / merchant id | `subject.merchant_ref` |
| order total (minor units) | `expected_authoritative_amount` |
| order currency | `expected_authoritative_currency` |
| payment complete + credit/entitlement rows | `credits[]` in witness JSON |
| no pending async jobs for that order | `processing_complete: true` |

## Endpoint sketch

See `examples/wordpress/pomra-witness.php`.

Expose:

- `POST /wc-api/pomra-webhook` (or your existing PSP callback) verifying `X-Timestamp` + `X-Signature`
- `GET /wp-json/pomra/v1/state?payment_ref=…` returning:

```json
{
  "payment_status": "pending|credited|paid|success",
  "credits": [{"credit_id":"…","amount":10000,"currency":"IRR"}],
  "processing_complete": true
}
```

## Run

```bash
pomra scan --assertion-file examples/scenarios/duplicate_initial.example.json \
  --webhook-url https://shop.example/wc-api/pomra-webhook \
  --witness-url https://shop.example/wp-json/pomra/v1/state \
  --secret "$WEBHOOK_SECRET"
```

Author assertions with Python (`sdk/python`) or JS (`sdk/js`) — WordPress never needs Go/Rust in the storefront.
