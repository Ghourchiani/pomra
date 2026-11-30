# مستندات API / HTTP (فارسی)

Pomra سرویس REST میزبانی‌شده نیست — **CLI** است.  
آنچه منتشر می‌شود قراردادهای **اختیاری** وب‌هوک و شاهد (+ `examples/mock-sut`) است.

| ابزار | مسیر |
|-------|------|
| OpenAPI 3 | [`../openapi/pomra-http.v0.1.yaml`](../openapi/pomra-http.v0.1.yaml) |
| Postman | [`../postman/`](../postman/) |
| راهنمای کامل EN | [`../API_DOCS.md`](../API_DOCS.md) |
| قرارداد انسانی | [`API.md`](API.md) |

```bash
make rest-test    # تست قرارداد با curl
```

Swagger UI / Insomnia همان فایل OpenAPI را import می‌کنند.
