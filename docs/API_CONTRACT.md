# API Contract (optional surfaces)

Pomra is a **CLI**, not a hosted REST API.  
These are the **optional** contracts you implement on *your* side.

**Machine-readable + Postman:** [`API_DOCS.md`](API_DOCS.md) · OpenAPI [`openapi/pomra-http.v0.1.yaml`](openapi/pomra-http.v0.1.yaml) · Postman [`postman/`](postman/)

## 1. Webhook stimulus (live mode only)

```http
POST {webhook-url}
Content-Type: application/json
X-Timestamp: <unix>
X-Signature: <hex hmac sha256 of "{ts}.{raw_body}">   # provider=generic
```

Optional dialects: Stripe-Signature · Standard Webhooks · PayPal CRC message (integrator RSA).

## 2. Witness JSON (recommended optional observe)

```http
GET {witness-url}?provider=&merchant_ref=&payment_ref=
```

```json
{
  "payment_status": "pending|credited|paid|success",
  "credits": [{"credit_id":"…","amount":10000,"currency":"IRR"}],
  "processing_complete": true
}
```

Same JSON shape is reused by GraphQL `pomraState`, Kafka/Rabbit HTTP snapshots, and Redis STRING values.

## 3. Assertion JSON (optional file input)

Schema: `pomra.assertion.v0.1` — see `examples/scenarios/`.

## 4. Report outputs (optional formats)

| Format | Flag | Mandatory? |
|--------|------|------------|
| JSON | default / `--format json` | default only |
| SARIF 2.1 | `--format sarif` | no |
| HTML | `--format html` | no |

## 5. Never required

Kafka · Redis · Rabbit · Postgres · GraphQL server · PayPal account · Stripe account · Python · Node · Rust toolchain at scan time.
