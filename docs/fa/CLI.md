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
| `crypto list` | الگوریتم‌های اختیاری امضا/رمز (`none` معتبر است) |
| `init [--dir] [--force]` | اسکفلد assertion + اکشن گیت‌هاب |
| `wow` / `demo` | سوئیت دمو + اسکوربرد |
| `scan …` | یک سناریو (آفلاین یا زنده) |
| `sign` / `verify` | گویش درگاه **یا** `--alg` (HMAC / Ed25519 / RSA) |
| `encrypt` / `decrypt` | رمز بدنه اختیاری (`aes-256-gcm` \| `none`) |
| `policy …` | وایت‌لیست/بلاک/ایگنور/آنلاک + قفل scheme |
| `history` | لاگ JSONL اختیاری اجراها |
| `report summarize` | کارت Compliance یک‌صفحه‌ای |
| `diff` | مقایسه دو گزارش (رگرسیون) |

## فلگ‌های مهم `scan`
- `--scenario` یا `--assertion-file`
- زنده: `--webhook-url` + `--witness-url` + `--secret`
- `--format json|sarif|html`
- `--log` / `--log-file` / `--alert-webhook`
- `--allow-private` · `--allow-weak-secret`
- `--url-scheme` · `--allow-host` / `--deny-host` / `--ignore-host` · `--policy-file`
- `--tls-insecure` · `--tls-ca` · `--history-file`
- `--targets-file` · `--targets-parallel` · `--target-id` / `--target-index`
- `--suite-file` · `--lock lab|prod`
- `--lang fa`

## امضا / رمز (اختیاری)
```bash
pomra crypto list
pomra sign --alg hmac-sha256 --secret S --body B --ts UNIX
pomra encrypt --alg aes-256-gcm --key K --body B --allow-weak-key true   # فقط دمو
pomra encrypt --alg none --body B    # plaintext صریح
```
جزئیات: [`CRYPTO.md`](CRYPTO.md) · انگلیسی کامل [`../CRYPTO.md`](../CRYPTO.md)

## سیاست شبکه / تاریخچه (اختیاری)
```bash
pomra policy list|allow|deny|ignore|unlock|check …
pomra history --limit 20
```
جزئیات: [`NETWORK.md`](NETWORK.md) · [`../NETWORK.md`](../NETWORK.md)

## قرارداد HTTP / تست
- OpenAPI + Postman: [`API_DOCS.md`](API_DOCS.md) · [`../API_DOCS.md`](../API_DOCS.md)
```bash
make rest-test
make sim
```

پلتفرم‌ها: لینوکس · macOS · ویندوز · داکر · K8s — [`PLATFORM.md`](PLATFORM.md)

جزئیات کامل انگلیسی: [`../CLI.md`](../CLI.md)
