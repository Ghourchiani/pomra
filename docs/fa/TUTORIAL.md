# آموزش — از صفر تا Pomra Score

حدود ۱۰ دقیقه. نیاز: Go یا باینری آماده.

## ۰) این ابزار چیست؟
**تست امنیتی محلی** برای وب‌هوک پرداخت. درگاه نیست. خریدار نهایی آن را نمی‌بیند.

## ۱) ساخت
```bash
cd /root/pomra
make test && make build
./bin/pomra explain --lang fa
./bin/pomra doctor --lang fa
```

## ۲) دمو آفلاین
```bash
./bin/pomra wow
```
اسکوربرد را می‌بینی. **خروج ۲ عادی است** (کنترل buggy عمدی داخل suite).

```bash
./bin/pomra demo --format html > /tmp/pomra-score.html
```

## ۳) یک سناریو
```bash
./bin/pomra scan --scenario forged
./bin/pomra scan --scenario verify_api_ok --provider zarinpal
./bin/pomra scan --assertion-file examples/scenarios/duplicate_initial.example.json
```

## ۴) زنده (اختیاری)
```bash
# ترمینال A
make mock-sut
# پیش‌فرض: 127.0.0.1:17913 و مسیر /pomra/*
# ترمینال B
./bin/pomra scan --scenario duplicate_initial \
  --webhook-url http://127.0.0.1:17913/pomra/webhook \
  --witness-url http://127.0.0.1:17913/pomra/state \
  --secret test-secret --allow-private --allow-weak-secret
# یا: make live-demo
```

## ۵) اتصال به اپ خودتان
1. امضای وب‌هوک را verify کنید (`generic`: `X-Timestamp` + `X-Signature`).
2. endpoint فقط‌خواندنی witness بسازید — [`API.md`](API.md).
3. همان `scan` را روی staging بزنید.

## ۶) init داخل ریپوی دیگر
```bash
./bin/pomra init --dir /path/to/app
```

## کدهای خروج
| کد | معنی |
|----|------|
| 0 | PASS |
| 1 | خطا/اعتبارسنجی ابزار |
| 2 | FAIL امنیتی |
| 3 | INCONCLUSIVE (شواهد ناقص) |

**قانون:** نبود شاهد ≠ PASS.

بعدی: [CLI.md](CLI.md) · [SECURITY.md](SECURITY.md) · انگلیسی: [../TUTORIAL.md](../TUTORIAL.md)
