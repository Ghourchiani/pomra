# Pomra — humanized copy pack (GH · IG · LI · YT · X · Bluesky · TG · Reddit · HN · Dev.to · PH · Discord + ghourchiani.ir)

Tone: calm engineer to engineer. No CTO titles. No “revolutionary” spam. Show the FAIL.

Regenerate assets: `python3 scripts/render_launch_pack.py` · `python3 scripts/render_demo_video.py`  
Site paste (blog + projects): [`GHOURCHIANI_SITE.md`](GHOURCHIANI_SITE.md) · drafts in `docs/site-drafts/`

---

## A. Asset map

### Stills
| File | Format | Use |
|------|--------|-----|
| `social/carousel/01-hook.jpg` … `06-cta.jpg` | 1080² slideshow | IG carousel · LI carousel · GH album |
| `social/before-after.jpg` | hybrid single | IG feed · LI · GH README |
| `social/trust-card.jpg` | single | IG · Stories highlight |
| `social/linkedin-post-fail.jpg` | single LI | LinkedIn organic |
| `social/linkedin-post-optional.jpg` | single LI | LinkedIn organic |
| `social/yt-thumb-*.jpg` | YT thumb | YouTube |
| `social/ig-reel-cover.jpg` | 9:16 cover | Reels cover |
| `social/github-social.jpg` | GH social | repo Open Graph |
| `social/avatar-1024.jpg` | avatar | all profiles |
| `logo/*` | mark/wordmark | watermark |

### Video
| File | Length | Ratio | Use |
|------|--------|-------|-----|
| `video/pomra-short-18s-9x16.mp4` | ~18s | 9:16 | IG Reels · YT Shorts · Stories |
| `video/pomra-short-12s-1x1.mp4` | ~12s | 1:1 | IG feed loop · LI native |
| `video/pomra-mid-30s-16x9.mp4` | 30s | 16:9 | YT mid · LI · GH release |
| `video/pomra-demo-60s.mp4` | 56s | 16:9 | YT long · GH release · talks |

---

## B. Alt text (accessibility — paste as-is)

| Asset | Alt |
|-------|-----|
| carousel/01 | Dark grid slide: word Pomra and line HTTP 200 is not paid |
| carousel/03 | Red FAIL slide: Pomra demo shows exit code 2 for double-credit |
| carousel/04 | Green scoreboard slide: shareable grade not vanity 100 |
| before-after | Split graphic: before webhook 200 credited wallet; after Evidence to Verdict replay caught |
| trust-card | List of trust rules including publish FAIL demos and optional-first |
| yt-thumb-fail | YouTube thumbnail with large red FAIL on purpose and Pomra |
| short-18s | Vertical silent video: Pomra intro, optional-first, intentional FAIL, pomra wow CTA |
| demo-60s | Landscape demo: what we test, intentional FAIL, scoreboard, human rules, try pomra wow |

---

## C. GitHub

### Repo description (short)
```
Local Evidence→Verdict CLI for payment webhooks. Not a gateway. Optional-first. We ship FAIL demos on purpose.
```

### About / topics
`payment-security` `webhooks` `cli` `golang` `evidence` `fintech-devtools` `oss`

### README blurb (hybrid — image + text)
```markdown
<p align="center">
  <img src="docs/media/social/before-after.jpg" alt="Before HTTP 200 credited the wallet; after Pomra Evidence→Verdict caught replay" width="720" />
</p>

Pomra turns webhook chaos into **Evidence → Verdict**.  
Local binary. Kafka/Redis stay optional. Shoppers never see this tool.

```bash
pomra wow    # scoreboard; exit 2 expected on buggy controls
pomra doctor # planned: 0
```
```

### Release notes paste
```
Pomra 0.1 — first public cut

- Evidence→Verdict CLI (exit 0/1/2/3)
- Intentional FAIL demo in `pomra wow`
- Optional witnesses/stimuli; nothing mandatory
- Linux / Windows (CMD+PS) / Docker / K8s manifests
- Media kit: docs/MEDIA_KIT.md · docs/media/COPY_PACK.md

Not a PSP. Not Binance/PayPal Complete.
```

### Issue / PR comment (friendly)
```
Thanks — if you can paste the exact `pomra` command (secrets redacted) and exit code, that helps a lot. Missing evidence should stay INCONCLUSIVE (exit 3), never a silent PASS.
```

---

## D. Instagram

### Carousel caption (slideshow) — EN
```
HTTP 200 is not proof of payment.

Pomra is a local CLI: Evidence → Verdict for payment webhooks.
We publish a FAIL demo on purpose — vanity 100 is not trust.

Not a gateway. Not SaaS. Kafka stays optional.
Shoppers never open this tool.

Try: pomra wow
Swipe for the rules →
```

### Carousel caption — FA
```
HTTP 200 یعنی «پرداخت شد» نیست.

Pomra یک CLI محلی است: Evidence → Verdict برای وب‌هوک پرداخت.
عمداً دموی FAIL می‌ذاریم — نمره ۱۰۰ تبلیغاتی اعتماد نیست.

درگاه نیست. SaaS نیست. کافکا اختیاری است.

امتحان: pomra wow
ورق بزن →
```

### Single-image caption (before/after)
```
Before: webhook returned 200 → we credited the wallet.
After: Evidence → Verdict → replay caught · exit 2.

That’s the whole product.
#pomra #webhooks #paymentsecurity #devtools
```

### Reel caption (short 9:16)
```
18 seconds. One rule: missing evidence ≠ PASS.
pomra wow
```

### First comment (pin)
```
Docs + media kit on GitHub. We’re an OSS CLI — not a company product pitch. Questions welcome.
```

### Story sequence (hybrid)
1. `ig-reel-cover` / short video  
2. carousel 03 FAIL  
3. poll: “Do you trust HTTP 200 for payouts?” Yes/No  
4. CTA sticker → GitHub link

---

## E. LinkedIn

### Post A — single (fail honesty)
```
We ship a FAIL demo on purpose.

Pomra is a local Evidence→Verdict CLI for payment webhooks.
If your tool only ever shows green, I don’t trust it.

Not a gateway. Nothing mandatory (Kafka/Redis/SaaS stay optional).
Shoppers never see this CLI — it’s for engineers who own the ledger.

pomra wow
```

**Image:** `linkedin-post-fail.jpg`  
**Alt:** see table B

### Post B — carousel (upload 01→06)
```
HTTP 200 ≠ paid.

A short carousel on what Pomra actually tests — and why we keep the red slides.

Built as OSS. Maintained by a person, not a “CTO of X” landing page.
```

### Post C — video native (12s square or 30s)
```
Silent 12s loop: optional-first, intentional FAIL, then `pomra wow`.

If useful, happy to answer “does this cover my PSP?” in the comments — with honest limits.
```

### Comment replies (ready)
```
Fair question — we’re dialect helpers + scenarios, not a certified partnership with any PSP. See docs/SUPPORT_MATRIX.md for the honest matrix.
```
```
Yes, Windows works: scripts\build.bat (CMD) or build.ps1 (PowerShell). Same .exe.
```

---

## F. YouTube

### Long video (60s) — title / description
**Title:** Pomra — HTTP 200 is not proof of payment (Evidence → Verdict CLI)  
**Thumb:** `yt-thumb-explain.jpg` or `yt-thumb-fail.jpg`

**Description:**
```
Pomra is a local CLI that turns payment-webhook chaos into Evidence → Verdict.

Not a payment gateway. Not SaaS. Optional-first (Kafka/Redis never required).
This demo includes an intentional FAIL (exit 2) — vanity scores are not the brand.

Chapters
0:00 What Pomra is
0:06 What we test
0:16 Intentional FAIL
0:26 Scoreboard
0:38 Human rules
0:48 Try: pomra wow

Links
GitHub / docs: (add when public)
Media kit: docs/MEDIA_KIT.md
Support: docs/SUPPORT.md

#pomra #webhooks #fintech #devtools #golang
```

### Shorts (18s 9:16)
**Title:** HTTP 200 ≠ paid — Pomra in 18s  
**Description:**
```
Local Evidence→Verdict CLI. We fail in public so your ledger doesn’t.
pomra wow
```

### Pinned comment
```
Timestamps in the description. Questions about Iran verify_api / Stripe dialects → docs, not “we’re partners.”
```

---

## G. Hybrid packs (what to post together)

| Pack | Pieces | Platform |
|------|--------|----------|
| **Slide story** | carousel 01–06 + caption C | IG · LI |
| **Honesty single** | before-after OR linkedin-post-fail + caption | IG · LI · GH |
| **Short motion** | short-18s + Reel caption | IG · YT Shorts |
| **Feed loop** | short-12s 1:1 + one-line CTA | IG · LI |
| **Long explain** | demo-60s + YT description | YT · GH Release |
| **Mid cut** | mid-30s + LI post C | LI · YT |

---

## H. Hashtags (light — don’t spam)
EN: `#pomra #webhooks #paymentsecurity #devtools #oss #golang`  
FA (IG): `#پومرا #وبهوک #امنیت_پرداخت #توسعه_دهنده`

---

## I. X / Twitter (@Ghourchiani)

Hard limit ~280. Prefer thread over mega-tweet. Image: `before-after.jpg` or `linkedin-post-fail.jpg`. Video: `short-12s-1x1.mp4`.

### Single tweet A — hook
```
HTTP 200 is not proof of payment.

Pomra = local Evidence→Verdict CLI for payment webhooks.
We ship a FAIL demo on purpose.

Not a gateway. Not SaaS. Kafka optional.

pomra wow
```

### Single tweet B — FAIL honesty
```
If your security tool only ever shows green, I don’t trust it.

Pomra’s demo exits 2 on purpose (double-credit / buggy control).
Missing evidence → INCONCLUSIVE, never silent PASS.
```

### Thread (1/5 → 5/5)
```
1/5 HTTP 200 ≠ paid.

Pomra turns webhook chaos into Evidence → Verdict.
Local binary. Shoppers never see this tool.

2/5 What we test: forgery, replay, duplicate credit, amount drift, concurrent race — plus dialect helpers (not “official PSP partnerships”).

3/5 Optional-first: Kafka / Redis / gRPC / exporters never required to run `pomra init` or `pomra wow`.

4/5 Verdicts are exit codes: 0 PASS · 1 soft · 2 FAIL · 3 INCONCLUSIVE.
We publish the red slides. Vanity 100 is not the brand.

5/5 Try: pomra wow
Docs + media kit on GitHub (when public).
Site: ghourchiani.ir
Maintainer: human OSS author — not a company landing page.
```

### Reply templates
```
Fair — we’re dialect helpers + scenarios, not a certified Stripe/Zarinpal partner. Matrix: docs/SUPPORT_MATRIX.md
```
```
Windows: scripts\build.bat or build.ps1 → same pomra.exe. Docker/K8s manifests under deploy/.
```

### Quote-tweet CTA (when repo is public)
```
Open-source cut of Pomra is up.
Local Evidence→Verdict for payment webhooks. Intentional FAIL in `pomra wow`.
```

---

## J. Bluesky

Same voice as X; slightly longer OK (~300). Prefer 1 image. No hashtag spam.

### Post A
```
HTTP 200 is not proof of payment.

Pomra is a local Evidence→Verdict CLI for payment webhooks.
We publish a FAIL demo on purpose — vanity scores are not trust.

Not a gateway. Not SaaS. Optional-first (Kafka stays optional).
Shoppers never open this tool.

Try: pomra wow
```

### Post B (alt)
```
Built Pomra as OSS: webhook evidence in → PASS/FAIL/INCONCLUSIVE out (exit 0/1/2/3).

If evidence is missing, you get INCONCLUSIVE — never a silent PASS.
That’s the whole product thesis.
```

### Thread (compact 3)
```
1/3 Pomra: local CLI. Evidence → Verdict for payment webhooks. Not a PSP.

2/3 Demo includes intentional FAIL (exit 2). Optional adapters never block the happy path.

3/3 pomra wow · docs on GitHub · ghourchiani.ir
```

---

## K. Threads / Mastodon

Reuse Bluesky post A. Mastodon CW optional: `devtools / payment security`.  
Alt text: table B. Attach `before-after.jpg`.

---

## L. Telegram (Tekoya_Learn · irscript_ai)

### Channel post — EN
```
Pomra — HTTP 200 ≠ paid

Local Evidence→Verdict CLI for payment webhooks.
We ship a FAIL demo on purpose.

• Not a gateway / not SaaS
• Kafka & Redis optional
• Linux · Windows · Docker · K8s

Try: pomra wow
Media: docs/MEDIA_KIT.md
```

### Channel post — FA
```
Pomra — HTTP ۲۰۰ یعنی «پرداخت شد» نیست

CLI محلی: Evidence → Verdict برای وب‌هوک پرداخت.
عمداً دموی FAIL می‌ذاریم.

• درگاه نیست / SaaS نیست
• کافکا و ردیس اختیاری
• لینوکس · ویندوز · داکر · کوبرنتیز

امتحان: pomra wow
رسانه: docs/MEDIA_KIT.md
```

### Pin / sticker pack note
Attach `short-18s-9x16.mp4` or carousel 03 FAIL as photo.

---

## M. Reddit

### r/golang · r/devops · r/netsec (title + body)
**Title:** Pomra — local Evidence→Verdict CLI for payment webhooks (intentional FAIL demo)

**Body:**
```
Pomra is a local CLI (Go + optional Rust crypto) that turns payment-webhook chaos into Evidence → Verdict.

Not a gateway. Not SaaS. Kafka/Redis/exporters stay optional.

Design rule: missing evidence → INCONCLUSIVE (exit 3), never silent PASS.
`pomra wow` includes an intentional FAIL (exit 2) so vanity “100/100” never becomes the brand.

Happy to answer honest-limit questions (dialect helpers ≠ PSP partnership).
```

### Comment (self)
```
Windows CMD/PS + Docker + K8s manifests included. Shoppers never see this tool — it’s for engineers who own the ledger.
```

---

## N. Hacker News

**Title:** Show HN: Pomra – Evidence→Verdict CLI for payment webhooks (ships FAIL demos)

**Text:**
```
Pomra is a local binary that runs named payment-webhook scenarios and returns PASS / FAIL / INCONCLUSIVE with exit codes 0/1/2/3.

It is not a payment gateway and not hosted SaaS. Optional witnesses (HTTP, SQL SELECT-only, Kafka observe, …) never block `pomra init`.

The public demo (`pomra wow`) intentionally fails a buggy control so the scoreboard isn’t a vanity 100.

Looking for feedback from people who’ve been burned by “HTTP 200, credit the wallet.”
```

---

## O. Dev.to / Hashnode

**Title:** HTTP 200 is not proof of payment — building Pomra (Evidence→Verdict CLI)

**Tags:** `security` `golang` `webhooks` `devtools` `opensource`

**Intro paste (first ~150 words):**
```
Most payment bugs I’ve seen weren’t exotic crypto — they were “webhook returned 200, so we credited the wallet.”

Pomra is a local Evidence→Verdict CLI. You run named scenarios (forgery, replay, double-credit, amount drift). Witnesses collect evidence. The tool returns PASS, FAIL, or INCONCLUSIVE — never a silent PASS when evidence is missing.

We ship a FAIL demo on purpose. Optional Kafka/Redis adapters stay optional. Not a gateway. Not SaaS.

Try: pomra wow
Full write-up + media: see the ghourchiani.ir blog draft in docs/media/GHOURCHIANI_SITE.md
```

---

## P. Product Hunt / Indie Hackers

**Tagline:** Local Evidence→Verdict CLI for payment webhooks — not a gateway.

**Description (short):**
```
Pomra turns webhook chaos into Evidence → Verdict on your machine.
Optional-first. Intentional FAIL demos. Exit codes you can trust in CI.
```

**Maker comment:**
```
Built as OSS by a human maintainer (not a company pitch). Happy to walk through limits — dialect helpers aren’t PSP certifications.
```

---

## Q. Discord / Slack paste

```
FYI — open-sourced Pomra: local Evidence→Verdict for payment webhooks.
`pomra wow` exits 2 on purpose (buggy control). Missing evidence → inconclusive.
Not SaaS. Kafka optional. Docs + MP4 in the media kit.
```

---

## R. Hybrid cross-post map (all channels)

| Pack | Assets | Where |
|------|--------|-------|
| Hook single | before-after OR fail still | X · Bluesky · Threads · Mastodon · LI · TG |
| Slide story | carousel 01–06 | IG · LI |
| Short motion | short-18s 9:16 | IG Reels · YT Shorts · TG |
| Feed loop | short-12s 1:1 | IG · LI · X |
| Mid | mid-30s 16:9 | LI · YT · GH Release |
| Long | demo-60s | YT · talks · Discord |
| Long-form | blog draft | ghourchiani.ir · Dev.to |
| Catalog | projects draft | ghourchiani.ir/projects |

Full site paste: [`GHOURCHIANI_SITE.md`](GHOURCHIANI_SITE.md)
