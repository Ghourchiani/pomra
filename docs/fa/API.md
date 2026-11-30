# قرارداد API (فارسی)

Pomra سرویس REST عمومی نیست — **CLI** است. قراردادها روی *اپ شما* پیاده می‌شوند.

OpenAPI + Postman + تست REST: [`../API_DOCS.md`](../API_DOCS.md) · [`../openapi/pomra-http.v0.1.yaml`](../openapi/pomra-http.v0.1.yaml)

## ۱) وب‌هوک (محرک)
```http
POST /webhook
Content-Type: application/json
X-Timestamp: <unix>
X-Signature: <hex HMAC-SHA256 of "{ts}.{raw_body}">   # provider=generic
```

گویش‌های اختیاری: Stripe · Standard Webhooks · Binance Pay · PayPal (CRC؛ RSA با شما).

## ۲) شاهد JSON (مشاهده)
```http
GET /state?provider=&merchant_ref=&payment_ref=
```
```json
{
  "payment_status": "pending|credited|paid|success",
  "credits": [{"credit_id":"c1","amount":10000,"currency":"IRR"}],
  "processing_complete": true
}
```

## ۳) Assertion
اسکیما: `pomra.assertion.v0.1` — نمونه: `examples/scenarios/`.

## هرگز اجباری نیست
Kafka · Redis · DB · حساب بایننس/پی‌پال · پایتون روی ماشین اسکن.

متن کامل: [`../API_CONTRACT.md`](../API_CONTRACT.md)
