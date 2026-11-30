# سیاست شبکه (اختیاری)

برای دمو/اسکن آفلاین لازم نیست. هدف‌های زنده (webhook / witness / api) همیشه SSRF دارند؛ لیست‌ها، قفل scheme، TLS و history فقط با فلگ/فایل روشن می‌شوند.

| کار | دستور |
|-----|--------|
| وایت‌لیست | `pomra policy allow HOST` · `--allow-host` |
| بلاک / بن | `pomra policy deny\|ban HOST` · `--deny-host` |
| ایگنور (خروج ۳) | `pomra policy ignore HOST` · `--ignore-host` |
| آنلاک | `pomra policy unlock HOST` |
| قفل scheme | `--url-scheme https` · `pomra policy set-scheme https` |
| TLS | `--tls-insecure` · `--tls-ca FILE` |
| تاریخچه | `--history-file` · `pomra history` |
| چند دامنه/IP | `--targets-file` · `--targets-parallel` · یک هاست خراب بقیه را متوقف نمی‌کند |
| K8s / Docker موازی | `job-scan-fleet*.yaml` · `docker-compose.fleet.yml` |

مرجع کامل: [`../NETWORK.md`](../NETWORK.md)
