# امنیت و اعتبارسنجی (فارسی)

ابزار تست محلی است؛ این کنترل‌ها جلوی آسیب به خودتان (SSRF/تزریق/DoS) را می‌گیرند.

| سطح | کنترل |
|-----|--------|
| Assertion | enum سناریو، regex برای ref، ارز ۳حرفی، سقف stimulus |
| Secret | حداقل ۸ کاراکتر مگر `--allow-weak-secret` |
| URL زنده | فقط http(s) · بلاک metadata · private مگر `--allow-private` |
| SQL شاهد | فقط SELECT · **UNION ممنوع** · بدون `;` و comment |
| GraphQL | mutation/subscription ممنوع |
| بدنه/پاسخ | سقف ~۱MiB · redirect≤۳ |

لیست انگلیسی: [`../SECURITY_CONTROLS.md`](../SECURITY_CONTROLS.md) · سیاست: [`../../SECURITY.md`](../../SECURITY.md)
