# مرجع CLI (فارسی)

```text
pomra <دستور> [فلگ‌ها]
```

## دستورات اصلی
| دستور | کار |
|-------|-----|
| `explain --lang fa` | توضیح ۱ثانیه / ۳ثانیه |
| `doctor --lang fa` | چه چیزی روشن/خاموش است |
| `capabilities` | کاتالوگ قابلیت‌ها (JSON) |
| `providers` / `adapters` | درگاه‌ها و شاهدها |
| `init [--dir] [--force]` | اسکفلد assertion + اکشن گیت‌هاب |
| `wow` / `demo` | سوئیت دمو + اسکوربرد |
| `scan …` | یک سناریو (آفلاین یا زنده) |
| `sign` / `verify` | کمک‌امضای HMAC |

## فلگ‌های مهم `scan`
- `--scenario` یا `--assertion-file`
- زنده: `--webhook-url` + `--witness-url` + `--secret`
- `--format json|sarif|html`
- `--log` / `--log-file` / `--alert-webhook`
- `--allow-private` · `--allow-weak-secret`
- `--lang fa`

جزئیات کامل انگلیسی: [`../CLI.md`](../CLI.md)
