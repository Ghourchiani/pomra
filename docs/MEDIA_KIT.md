# Pomra Media Kit

Honest assets for a release people can trust — and share.

**Location:** `docs/media/`  
**Brand tokens:** `docs/media/brand-tokens.css`  
**Regenerate:** `python3 scripts/render_social_stills.py` · `python3 scripts/render_demo_video.py` · `python3 scripts/render_launch_pack.py`  
**Copy / all channels:** [`media/COPY_PACK.md`](media/COPY_PACK.md)  
**ghourchiani.ir blog + projects:** [`media/GHOURCHIANI_SITE.md`](media/GHOURCHIANI_SITE.md) · [`site-drafts/`](site-drafts/)

---

## 1. Human voice (read before posting)

Pomra is a **local Evidence → Verdict CLI**, not a payment gateway and not SaaS.

| Do | Don't |
|---|---|
| Show a real FAIL in demos | Fake “100/100 forever” vanity |
| Say “HTTP 200 ≠ paid” | Claim Binance/PayPal Complete |
| Name optional pieces (Kafka, exporters) | Imply everything is mandatory |
| Link EN + FA docs and real contacts | Anonymous “team@” only |
| Credit shoppers stay out of this tool | Scare end-users with security jargon |

**Tone:** calm engineer talking to another engineer. Short sentences. Admit limits. Prefer screenshots of exit codes over stock “fintech rocket” art.

**Tagline options (pick one):**
- Webhook truth before money moves.
- HTTP 200 is not proof of payment.
- Evidence → Verdict. Local. Optional-first.

---

## 2. Logo

| File | Use |
|---|---|
| `media/logo/pomra-mark.svg` | Favicon, avatar, watermark |
| `media/logo/pomra-wordmark.svg` | Headers, README hero |
| `media/logo/pomra-logo-mark.jpg` | Raster fallback / social |

Colors: bg `#0b0f0e`, ink `#e8f0ec`, mute `#8aa396`, pass `#3dd68c`, fail `#ff5c5c`. Sharp corners — evidence, not soft SaaS.

---

## 3. Social stills

| File | Size | Channel |
|---|---|---|
| `media/social/github-social.jpg` | **1280×640** | GitHub **Social preview** (Settings → General → upload) |
| `media/social/pomra-og-cover.jpg` | 1280×720 | OG / link unfurl / README |
| `media/social/linkedin-cover.jpg` | 1200×627 | LinkedIn / blog |
| `media/social/x-header.jpg` | 1500×500 | X/Twitter banner |
| `media/social/avatar-1024.jpg` | 1024² | Profile picture |
| `media/social/trust-card.jpg` | 1080² | Instagram / Stories trust |
| `media/social/before-after.jpg` | 1280×640 | Meme / carousel |
| `media/social/pomra-story-pass.jpg` | Story | Pass narrative |
| `media/social/pomra-story-fail.jpg` | Story | **Always post with Pass** — honesty |

Suggested carousel order: OG → before/after → FAIL story → PASS story → trust card → CTA (`pomra wow`).

---

## 4. Demo video

| File | Notes |
|---|---|
| `media/video/pomra-demo-60s.mp4` | ~56s, 1280×720, H.264, captions burned in |

Narrative beats: product truth → what we test → **intentional FAIL** → scoreboard (honest grade) → human rules → try it.

**Captions for upload (burned in already; paste for YouTube):**

```
0:00  Pomra — HTTP 200 is not proof of payment truth
0:06  What we actually test (forgery, replay, amount, Iran verify_api)
0:16  Demo includes a buggy control — FAIL · exit 2
0:26  Scoreboard — shareable, not vanity 100
0:38  Human rules — optional-first, missing evidence ≠ PASS
0:48  Try: pomra wow · docs/INDEX.md
```

---

## 5. Trust kit (beyond one video)

These are the habits that make people forward you — not the MP4 alone:

1. **Publish red:** every release notes a FAIL scenario you fixed or still track.
2. **Same truth EN/FA:** `docs/INDEX.md` ↔ `docs/fa/`.
3. **Named humans:** `docs/SUPPORT.md` / `docs/fa/CONTACT.md` → ghourchiani.ir + BTF-Kabir-2020.
4. **Optional-first law:** Kafka, notify, exporters never block `pomra init`.
5. **Shopper-safe:** admin/dev tool only; UX copy never addresses end-customers.
6. **Reproducible demo:** `pomra wow` + this media kit = one paste for Discord/Telegram.

---

## 6. Launch paste (EN)

```
Pomra — local CLI that turns webhook chaos into Evidence → Verdict.

Not a gateway. Not SaaS. Optional Kafka/notify/exporters.
We ship a FAIL demo on purpose so “100/100” never becomes the brand.

Try: pomra wow
Docs: docs/INDEX.md
Support: ghourchiani.ir · github.com/BTF-Kabir-2020
Media: docs/MEDIA_KIT.md
```

---

## 7. License of assets

Brand files under `docs/media/` may be used when talking about Pomra (posts, talks, README). Do not imply partnership with Binance, PayPal, or Iranian PSPs. Do not rebrand as a payment processor.
