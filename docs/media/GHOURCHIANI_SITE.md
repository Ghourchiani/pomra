# Pomra → ghourchiani.ir (paste pack)

Ready-to-drop content for when you publish Pomra on the personal site.  
Does **not** auto-deploy — copy into `ghourchiani/` when you choose.

Live site targets:
- Projects list: `frontend/src/data/projects.ts`
- Project pages: `frontend/src/content/{en,fa}/projects/pomra.md`
- Blog posts: `frontend/src/content/{en,fa}/posts/pomra-evidence-verdict-cli.md`
- URLs: `/projects/pomra` · `/fa/projects/pomra` · `/blog/pomra-evidence-verdict-cli` · `/fa/blog/pomra-evidence-verdict-cli`

Voice: OSS author. **No CTO / employer claims** (see `docs/BRAND_VOICE.md`).

Draft files also live under `docs/site-drafts/` (same body, ready to `cp`).

---

## 1. `projects.ts` entry (paste near top of array)

```ts
  {
    id: 'pomra',
    title: 'Pomra Evidence→Verdict CLI',
    titleFa: 'CLI پومرا — Evidence→Verdict',
    description:
      'Local Evidence→Verdict CLI for payment webhooks — not a gateway. Optional-first (Kafka/Redis never required). Ships intentional FAIL demos; missing evidence ≠ PASS.',
    descriptionFa:
      'CLI محلی Evidence→Verdict برای وب‌هوک پرداخت — درگاه نیست. اختیاری‌محور (کافکا/ردیس اجباری نیست). دموی FAIL عمدی؛ نبود شاهد ≠ PASS.',
    stack: ['Go', 'Rust', 'CLI', 'Webhooks', 'Docker'],
    // repo: 'https://github.com/…/pomra',  // fill when public
    docs: 'https://ghourchiani.ir/projects/pomra',
    featured: true,
  },
```

Suggested order: after `opencode-browser-agent` or near other CLIs (`wireglass`, `apt-mirror-pro`).

---

## 2. Project page — English

Path: `frontend/src/content/en/projects/pomra.md`

```markdown
---
title: Pomra
description: Local Evidence→Verdict CLI for payment webhooks — not a gateway. Optional-first. Intentional FAIL demos. Exit 0/1/2/3.
lang: en
permalink: /projects/pomra
stack: ["Go", "Rust", "CLI", "Webhooks", "Docker"]
updatedDate: 2026-11-30
---

Pomra is a **local** CLI that turns payment-webhook chaos into **Evidence → Verdict**. Named scenarios collect evidence through optional witnesses; the tool returns PASS, FAIL, or INCONCLUSIVE with exit codes `0 / 1 / 2 / 3`.

It is **not** a payment gateway, **not** hosted SaaS, and **not** a PSP partnership badge. Kafka, Redis, gRPC, and exporters stay optional — they never block `pomra init` or `pomra wow`.

## Direct answer

One binary on your machine. You run scenarios (forgery, replay, double-credit, amount drift, concurrent race). Witnesses observe HTTP, SQL (SELECT-only), GraphQL, Kafka/Rabbit snapshots, Redis GET, and more — only if you opt in. Missing evidence becomes **INCONCLUSIVE**, never a silent PASS. The public demo (`pomra wow`) **intentionally fails** a buggy control so vanity “100/100” never becomes the brand.

## What it tests

- **Forgery / signature** — wrong or missing HMAC fails closed where evidence exists.
- **Replay** — reused delivery IDs or payloads should not credit twice.
- **Duplicate credit** — same payment, multiple wallet writes.
- **Amount drift** — ledger amount ≠ webhook amount.
- **Concurrency** — race-shaped double application.
- **Dialect helpers** — scenario packs for common webhook shapes (honest matrix in docs — not “we’re official partners”).

## Platforms

Linux and Windows (CMD + PowerShell build scripts), Docker image, and Kubernetes manifests under `deploy/`. Cross-build notes in `docs/PLATFORM.md`.

## Honest limits

- Not a PCI auditor substitute. Not Binance/PayPal/Zarinpal Complete.
- Provider coverage is a **support matrix**, not a certification.
- Optional adapters can be wrong if *your* wiring is wrong — Pomra grades evidence you feed it.
- Shoppers never see this tool; it is for engineers who own the ledger.

## Try

```sh
pomra wow      # scoreboard; exit 2 expected on buggy control
pomra doctor   # planned: 0
```

## Links

- Docs index: repo `docs/INDEX.md`
- Media kit (stills + video + captions): `docs/MEDIA_KIT.md` · `docs/media/COPY_PACK.md`
- Support / contact: [ghourchiani.ir/contact](/contact) · [about](/about)
- Related: [Wireglass](/projects/wireglass) (connection evidence) · [aurum-rs](/projects/aurum-rs) (local finance tooling)
```

---

## 3. Project page — فارسی

Path: `frontend/src/content/fa/projects/pomra.md`

```markdown
---
title: پومرا (Pomra)
description: "CLI محلی Evidence→Verdict برای وب‌هوک پرداخت — درگاه نیست. اختیاری‌محور. دموی FAIL عمدی. خروج ۰/۱/۲/۳."
lang: fa
permalink: /fa/projects/pomra
stack: ["Go", "Rust", "CLI", "Webhooks", "Docker"]
updatedDate: 2026-11-30
---

Pomra یک **CLI محلی** است که هرج‌ومرج وب‌هوک پرداخت را به **Evidence → Verdict** تبدیل می‌کند. سناریوهای نام‌دار از طریق شاهدهای اختیاری شاهد جمع می‌کنند؛ خروجی PASS / FAIL / INCONCLUSIVE با کد خروج `۰ / ۱ / ۲ / ۳` است.

**درگاه پرداخت نیست**، SaaS میزبانی‌شده نیست، و نشان «شراکت رسمی PSP» هم نیست. کافکا، ردیس، gRPC و صادرکننده‌ها اختیاری‌اند — هیچ‌کدام `pomra init` یا `pomra wow` را قفل نمی‌کند.

## پاسخ مستقیم

یک باینری روی دستگاه خودت. سناریوها (جعل، replay، اعتبار دوبل، انحراف مبلغ، race همزمان) را اجرا می‌کنی. شاهدها در صورت انتخاب تو HTTP، SQL فقط‌خواندنی، GraphQL، اسنپ‌شات Kafka/Rabbit، Redis GET و غیره را می‌بینند. نبود شاهد یعنی **INCONCLUSIVE** — هرگز PASS خاموش. دموی عمومی (`pomra wow`) عمداً یک کنترل باگ‌دار را **FAIL** می‌کند تا نمرهٔ تبلیغاتی ۱۰۰ هویت برند نشود.

## چه چیزی را می‌آزماید

- **جعل / امضا** — HMAC غلط یا غایب وقتی شاهد هست، بسته می‌ماند.
- **Replay** — delivery تکراری نباید دوبار اعتبار بزند.
- **اعتبار دوبل** — یک پرداخت، چند نوشتن کیف پول.
- **انحراف مبلغ** — مبلغ لجر ≠ مبلغ وب‌هوک.
- **هم‌زمانی** — شکل race برای اعمال دوبل.
- **کمک‌گویش‌ها** — بسته‌های سناریو برای شکل‌های رایج وب‌هوک (ماتریس صادقانه در docs — نه «شریک رسمی»).

## پلتفرم‌ها

لینوکس و ویندوز (اسکریپت CMD + PowerShell)، ایمیج Docker، و مانیفست Kubernetes در `deploy/`. جزئیات: `docs/PLATFORM.md` / `docs/fa/PLATFORM.md`.

## محدودیت‌های صادقانه

- جایگزین ممیزی PCI نیست. Complete بایننس/پی‌پال/زرین‌پال نیست.
- پوشش درگاه = **ماتریس پشتیبانی**، نه گواهینامه.
- آداپتر اختیاری اگر سیم‌کشی تو غلط باشد غلط گزارش می‌دهد — Pomra شاهد ورودی را نمره می‌دهد.
- خریدار نهایی این ابزار را نمی‌بیند؛ برای مهندسی است که مالک لجر است.

## امتحان

```sh
pomra wow      # تابلو امتیاز؛ روی کنترل باگ‌دار خروج ۲ انتظار می‌رود
pomra doctor   # برنامه‌ریزی‌شده: ۰
```

## لینک‌ها

- فهرست مستندات: `docs/INDEX.md` · فارسی `docs/fa/`
- کیت رسانه: `docs/MEDIA_KIT.md` · `docs/media/COPY_PACK.md`
- تماس: [فرم تماس](/fa/contact) · [درباره](/fa/about)
- مرتبط: [Wireglass](/fa/projects/wireglass) · [aurum-rs](/fa/projects/aurum-rs)
```

---

## 4. Blog post — English

Path: `frontend/src/content/en/posts/pomra-evidence-verdict-cli.md`  
URL: `/blog/pomra-evidence-verdict-cli`

```markdown
---
title: HTTP 200 is not proof of payment — Pomra (Evidence→Verdict CLI)
description: Why webhook 200 ≠ paid, and how a local Evidence→Verdict CLI (Pomra) grades payment controls without becoming a gateway.
lang: en
pubDate: 2026-11-30
tags: [engineering, security, golang, webhooks]
---

Most expensive payment bugs are boring: the webhook returned **HTTP 200**, so the wallet was credited. No second check. No replay guard. No honest “we don’t know yet.”

## Direct answer

[Pomra](/projects/pomra) is a **local** Evidence→Verdict CLI for payment webhooks. It is not a gateway and not SaaS. You run named scenarios; optional witnesses collect evidence; the tool returns PASS / FAIL / INCONCLUSIVE with exit codes `0 / 1 / 2 / 3`. Missing evidence never becomes a silent PASS. The public demo (`pomra wow`) includes an **intentional FAIL** so vanity scores never become the brand.

## The failure mode

1. PSP (or your mock) POSTs a webhook.
2. Handler returns 200 quickly.
3. Downstream credits money.
4. Replay, forged signature, or double-delivery arrives later — and credits again.

Logs look “healthy.” Customers see double balance. Engineers argue about Kafka topics that were never required for the bug to exist.

## What Pomra does instead

- **Evidence first** — assertions and witnesses, not vibes.
- **Verdict second** — PASS / FAIL / INCONCLUSIVE mapped to process exit codes for CI.
- **Optional-first** — Kafka, Redis, gRPC bridges, exporters never block `pomra init`.
- **Human voice** — FAIL demos published on purpose; shoppers never see this CLI.

Dialect helpers exist for common webhook shapes. That is **not** the same as “official PSP partnership.” The honest matrix lives in the repo docs.

## Platforms

Linux, Windows (CMD + PowerShell), Docker, Kubernetes manifests. Same binary story — see project page and `PLATFORM` docs in the repo.

## Try / next

```sh
pomra wow
```

- Project: [/projects/pomra](/projects/pomra)
- Media kit (carousel, short/mid/long video, captions): in-repo `docs/MEDIA_KIT.md`
- Author: [/about](/about) · contact [/contact](/contact)

If you’ve been burned by “200 means paid,” the useful conversation is evidence — not another dashboard that only paints green.
```

---

## 5. Blog post — فارسی

Path: `frontend/src/content/fa/posts/pomra-evidence-verdict-cli.md`  
URL: `/fa/blog/pomra-evidence-verdict-cli`

```markdown
---
title: HTTP ۲۰۰ یعنی «پرداخت شد» نیست — Pomra (CLI از Evidence تا Verdict)
description: چرا ۲۰۰ وب‌هوک مساوی پرداخت نیست و CLI محلی Pomra بدون تبدیل‌شدن به درگاه، کنترل‌های پرداخت را نمره می‌دهد.
lang: fa
pubDate: 2026-11-30
tags: [engineering, security, golang, webhooks]
---

گران‌ترین باگ‌های پرداخت معمولاً پیچیده نیستند: وب‌هوک **HTTP ۲۰۰** برگرداند، پس کیف پول شارژ شد. بدون چک دوم. بدون ضد‌replay. بدون «هنوز نمی‌دانیم» صادقانه.

## پاسخ مستقیم

[Pomra](/fa/projects/pomra) یک CLI **محلی** از نوع Evidence→Verdict برای وب‌هوک پرداخت است. درگاه نیست و SaaS نیست. سناریوی نام‌دار اجرا می‌کنی؛ شاهدهای اختیاری شاهد جمع می‌کنند؛ خروجی PASS / FAIL / INCONCLUSIVE با کد `۰ / ۱ / ۲ / ۳` است. نبود شاهد هرگز PASS خاموش نمی‌شود. دموی عمومی (`pomra wow`) یک **FAIL عمدی** دارد تا نمرهٔ تبلیغاتی هویت برند نشود.

## الگوی شکست

1. PSP (یا ماک خودت) وب‌هوک می‌فرستد.
2. هندلر سریع ۲۰۰ می‌دهد.
3. پایین‌دست پول می‌زند.
4. replay یا امضای جعلی یا delivery دوبل می‌آید — و دوباره شارژ می‌کند.

لاگ «سالم» به نظر می‌رسد. مشتری موجودی دوبل می‌بیند. بحث تیم می‌رود سمت Kafka؛ در حالی که برای وجود باگ اصلاً Kafka لازم نبود.

## Pomra چه می‌کند

- **اول شاهد** — assertion و witness، نه حس و حال.
- **بعد حکم** — PASS / FAIL / INCONCLUSIVE برای CI با کد خروج.
- **اختیاری‌محور** — کافکا، ردیس، پل gRPC و exporter هیچ‌کدام `pomra init` را قفل نمی‌کند.
- **صدای انسانی** — دموی قرمز عمدی؛ خریدار نهایی این CLI را نمی‌بیند.

کمک‌گویش برای شکل‌های رایج وب‌هوک هست؛ این با «شریک رسمی PSP» یکی نیست. ماتریس صادقانه در مستندات مخزن است.

## پلتفرم

لینوکس، ویندوز (CMD + PowerShell)، Docker، مانیفست Kubernetes. جزئیات در صفحهٔ پروژه و `PLATFORM`.

## امتحان / ادامه

```sh
pomra wow
```

- پروژه: [/fa/projects/pomra](/fa/projects/pomra)
- کیت رسانه: در مخزن `docs/MEDIA_KIT.md`
- نویسنده: [/fa/about](/fa/about) · تماس [/fa/contact](/fa/contact)

اگر با «۲۰۰ یعنی پرداخت» سوخته‌ای، گفتگوی مفید دربارهٔ شاهد است — نه داشبورد دیگری که فقط سبز رنگ می‌کند.
```

---

## 6. SEO / IndexNow / backlog note

When shipping on the site, also:

1. Add row to `docs/strategy/content-backlog.md`:
   `| Pomra Evidence→Verdict | /blog/pomra-evidence-verdict-cli | draft |`
2. OG image: reuse `pomra/docs/media/social/github-social.jpg` or `before-after.jpg` (copy into site `public/` if needed).
3. Internal links from [/projects](/projects) automatically via `projects.ts`.
4. Optional surname/expertise mention later — only if evidence-backed; don’t invent awards.

---

## 7. Wire checklist (when you say “publish on site”)

- [ ] Copy `docs/site-drafts/en/projects/pomra.md` → `ghourchiani/frontend/src/content/en/projects/`
- [ ] Copy `docs/site-drafts/fa/projects/pomra.md` → `…/fa/projects/`
- [ ] Copy EN+FA posts from `docs/site-drafts/{en,fa}/posts/`
- [ ] Insert `projects.ts` entry (§1)
- [ ] Fill GitHub `repo` URL when public
- [ ] Build/preview frontend; check `/projects/pomra` + `/fa/blog/pomra-evidence-verdict-cli`
- [ ] Update content-backlog + memory
EOF
