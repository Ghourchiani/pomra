# رمزنگاری و امضا (اختیاری)

Pomra **بدون رمز** را انتخاب معتبر می‌داند. بسیاری از وب‌هوک‌ها فقط HTTPS + HMAC دارند.

لیست زنده: `pomra crypto list`  
متن کامل انگلیسی: [`../CRYPTO.md`](../CRYPTO.md)

## لایه‌ها
| لایه | معنی |
|------|------|
| بدون رمز / `none` | بدنهٔ plaintext — پیش‌فرض راحت |
| امضا | HMAC-SHA256/512/1 · Ed25519 · RSA-SHA256 |
| رمز بدنه | AES-256-GCM (اختیاری) |

هیچ الگوریتمی اجباری نیست.

```bash
pomra sign --alg hmac-sha256 --secret S --body B --ts UNIX
pomra encrypt --alg none --body '{"ok":true}'
pomra encrypt --alg aes-256-gcm --key K --body B --allow-weak-key true  # فقط دمو محلی
```

محدودیت صادقانه: HSM/KMS و cipher اختصاصی PSP داخل Core نیست — اختیاری اضافه می‌شود.
