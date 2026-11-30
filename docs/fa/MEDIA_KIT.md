# کیت رسانه Pomra

دارایی‌های صادق برای ریلیزی که بشود به آن اعتماد کرد — و فوروارد کرد.

**مسیر:** `docs/media/`  
**توکن برند:** `docs/media/brand-tokens.css`  
**بازتولید:** `python3 scripts/render_social_stills.py` · `python3 scripts/render_demo_video.py` · `python3 scripts/render_launch_pack.py`  
**کپی همه کانال‌ها:** [`../media/COPY_PACK.md`](../media/COPY_PACK.md)  
**بلاگ + پروژه‌های ghourchiani.ir:** [`../media/GHOURCHIANI_SITE.md`](../media/GHOURCHIANI_SITE.md) · [`../site-drafts/`](../site-drafts/)

---

## ۱. صدای انسانی (قبل از پست بخوان)

Pomra یک **CLI محلی Evidence → Verdict** است؛ درگاه پرداخت و SaaS نیست.

| بکن | نکن |
|---|---|
| در دمو FAIL واقعی نشان بده | وانمود «همیشه ۱۰۰/۱۰۰» |
| بگو «HTTP 200 یعنی پرداخت‌شده نیست» | ادعا کن Binance/PayPal کامل است |
| اختیاری‌ها را نام ببر (Kafka، export) | طوری حرف بزن که همه اجباری به‌نظر برسند |
| داک EN+FA و کانال واقعی پشتیبانی لینک کن | فقط ایمیل بی‌نام |
| بگو خریدار نهایی با این ابزار کار ندارد | کاربر نهایی را با ژargon امنیتی بترسان |

**لحن:** مهندس آرام با مهندس دیگر. جمله کوتاه. محدودیت را بپذیر. اسکرین شات exit code بهتر از تصویر موشک فین‌تک است.

**شعارها (یکی را انتخاب کن):**
- حقیقت وب‌هوک قبل از جابه‌جایی پول.
- HTTP 200 اثبات پرداخت نیست.
- Evidence → Verdict. محلی. اول اختیاری.

---

## ۲. لوگو

| فایل | کاربرد |
|---|---|
| `media/logo/pomra-mark.svg` | فاوآیکون، آواتار |
| `media/logo/pomra-wordmark.svg` | هدر، README |
| `media/logo/pomra-logo-mark.jpg` | رستر / سوشال |

رنگ‌ها: bg `#0b0f0e`، ink `#e8f0ec`، mute `#8aa396`، pass `#3dd68c`، fail `#ff5c5c`. گوشه تیز — مدرک، نه SaaS نرم.

---

## ۳. استیل سوشال

| فایل | کانال |
|---|---|
| `pomra-og-cover.jpg` | آنفورل لینک / گیت‌هاب |
| `linkedin-cover.jpg` | لینکدین / بلاگ |
| `x-header.jpg` | بنر X |
| `avatar-1024.jpg` | عکس پروفایل |
| `trust-card.jpg` | کارت اعتماد |
| `before-after.jpg` | کاروسل / میم |
| `pomra-story-pass.jpg` / `…-fail.jpg` | استوری — **قرمز را هم پست کن** |

ترتیب پیشنهادی کاروسل: OG → قبل/بعد → FAIL → PASS → trust → CTA (`pomra wow`).

---

## ۴. ویدیو دمو

`media/video/pomra-demo-60s.mp4` — حدود ۵۶ثانیه، ۷۲۰p، کپشن داخل فریم.

ضرباهنگ: حقیقت محصول → چه تست می‌کنیم → **FAIL عمدی** → اسکوربورد صادق → قوانین انسانی → امتحان کن.

---

## ۵. کیت اعتماد (فراتر از یک ویدیو)

1. **قرمز را منتشر کن** — هر ریلیز یک FAIL واقعی.
2. **یک حقیقت EN/FA** — `docs/INDEX.md` ↔ `docs/fa/`.
3. **انسان نام‌دار** — پشتیبانی: ghourchiani.ir و BTF-Kabir-2020.
4. **قانون اختیاری‌اول** — Kafka و notify جلوی `init` را نگیرند.
5. **امن برای خریدار** — فقط ادمین/دولوپر.
6. **دمو قابل تکرار** — `pomra wow` + این کیت = یک پیست برای تلگرام/دیسکورد.

---

## ۶. متن لانچ (FA)

```
Pomra — CLI محلی که هرج‌ومرج وب‌هوک را به Evidence → Verdict تبدیل می‌کند.

درگاه نیست. SaaS نیست. Kafka/notify اختیاری است.
عمداً دموی FAIL می‌فرستیم تا «۱۰۰/۱۰۰» برند نشود.

امتحان: pomra wow
داک: docs/fa/
پشتیبانی: ghourchiani.ir · github.com/BTF-Kabir-2020
رسانه: docs/fa/MEDIA_KIT.md
```

---

## ۷. مجوز دارایی‌ها

فایل‌های `docs/media/` برای صحبت درباره Pomra آزادند. شراکت با Binance/PayPal/PSPها را القا نکنید. به‌عنوان درگاه پرداخت برند نکنید.
