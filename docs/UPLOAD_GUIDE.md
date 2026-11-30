# راهنمای آپلود و ریلیز Pomra (گام‌به‌گام)

> **مخاطب:** نگهدارنده. ریپوی عمومی الان زنده است: [BTF-Kabir-2020/pomra](https://github.com/BTF-Kabir-2020/pomra).  
> کاربر عادی: [`../README.fa.md`](../README.fa.md).

این راهنما برای ریلیز بعدی / چک Social preview است. چک‌لیست کوتاه: [`RELEASE.md`](RELEASE.md).

---

## A. قبل از هر چیز (لوکال — باید سبز باشد)

```bash
cd /root/pomra
make test && make build
./bin/pomra doctor | grep 'planned: 0'
./bin/pomra wow; test $? -eq 2
```

اگر یکی قرمز است، آپلود نکن.

---

## B0. قبل از ریپو — اجباری (از PREFLIGHT)

بخوان: [`PREFLIGHT_AUDIT.md`](PREFLIGHT_AUDIT.md)

1. **هیستوری PayTruth را push نکن.** شاخهٔ `backup/paytruth-history` فقط بکاپ لوکال است — remote نکن.  
2. مسیر قفل: `github.com/BTF-Kabir-2020/pomra` (هم‌تراز با اکانت و `go.mod`).  
3. README را به `docs/launch/HIRING_*` لینک نده.  
4. قبل از آپلود: `make test && make rest-test && make sim` باید سبز باشند.  
5. عادت «ریلیز → شرم → دیلیت ریپو» را کنار بگذار.

## B. ساخت ریپوی GitHub

1. در GitHub ریپوی **`BTF-Kabir-2020/pomra`** بساز (یا اول Private برای ۲۴ ساعت تست). مسیر ماژول از قبل قفل است — عوض نکن.
2. Description (About):
   ```
   Local Evidence→Verdict CLI for payment webhooks. Not a gateway. Optional-first. We ship FAIL demos on purpose.
   ```
3. Topics: `payment-security` `webhooks` `cli` `golang` `oss` `devtools`
4. **Settings → General → Social preview** → آپلود  
   `docs/media/social/github-social.jpg` (۱۲۸۰×۶۴۰)
5. Issues را روشن بگذار. Discussions اختیاری.

---

## C. اولین push

از روی سرور (یا لپ‌تاپ):

```bash
cd /root/pomra
git status
git remote add origin git@github.com:OWNER/pomra.git   # OWNER را عوض کن
# اگر هنوز commitهای محلی شلوغ‌اند، یک commit تمیز از وضعیت فعلی بساز (وقتی خودت خواستی)
git push -u origin master
```

**نکته:** تا خودت نگویی، من commit/push نمی‌کنم.

فایل‌های حساس (`bin/`, `.venv`, `target/`, `.env`) در `.gitignore` هستند — چک کن `git status` چیز سری ندهد.

---

## D. تگ و Release خودکار

```bash
git tag -a v0.1.0 -m "Pomra 0.1.0"
git push origin v0.1.0
```

Workflow: `.github/workflows/release.yml`  
→ باینری linux/mac/windows + `SHA256SUMS.txt` → GitHub Release.

صبر کن Actions سبز شود. صفحهٔ Release را باز کن و فایل‌ها را ببین.

---

## E. بعد از Release (۵ دقیقه)

| کار | جزئیات |
|-----|--------|
| README | همان before-after و لینک Release |
| Docker اختیاری | `docker build -t ghcr.io/OWNER/pomra:0.1.0 .` و push اگر خواستی |
| Homebrew | بعداً: `packaging/homebrew/pomra.rb` را با sha256 واقعی پر کن |
| npm/PyPI | **نکن** برای v0.1 |

---

## F. اولین اعلام عمومی (پیشنهادی — کم‌حجم)

فقط **یکی** از این‌ها روز اول:

1. X یا Bluesky — متن §I یا §J در [`media/COPY_PACK.md`](media/COPY_PACK.md)  
2. یا تلگرام Tekoya — متن §L  
3. تصویر: `docs/media/social/before-after.jpg` یا FAIL carousel

کاروسل کامل و YouTube را روز ۲–۳ بگذار.

---

## G. سایت ghourchiani.ir (اختیاری، بعد از ریپو)

```bash
# وقتی خواستی روی سایت برود:
cp docs/site-drafts/en/projects/pomra.md  /root/ghourchiani/frontend/src/content/en/projects/
cp docs/site-drafts/fa/projects/pomra.md  /root/ghourchiani/frontend/src/content/fa/projects/
cp docs/site-drafts/en/posts/pomra-evidence-verdict-cli.md /root/ghourchiani/frontend/src/content/en/posts/
cp docs/site-drafts/fa/posts/pomra-evidence-verdict-cli.md /root/ghourchiani/frontend/src/content/fa/posts/
# + ورودی projects.ts از docs/media/GHOURCHIANI_SITE.md §1
# + repo URL واقعی
```

جزئیات: [`media/GHOURCHIANI_SITE.md`](media/GHOURCHIANI_SITE.md).

---

## H. چه چیزی عمداً بعد از آپلود می‌ماند

| مورد | چرا |
|------|-----|
| قرارداد شرکت / اسپانسر / SLA | محصول تجاری جداست |
| Complete بودن همه PSPها | فقط `generic` Complete است |
| Live e2e مقابل sandbox بایننس/زرین‌پال در CI | نیاز به اکانت/راز واقعی |
| `brew tap` / npm publish | بعد از کاربر واقعی |

این‌ها «نقص آپلود» نیستند — مرز v0.1 هستند و در SUPPORT_MATRIX نوشته شده‌اند.

---

## I. اگر گیر کردی

1. `docs/RELEASE.md`  
2. `docs/SUPPORT.md`  
3. Issue template باگ روی همان ریپو
