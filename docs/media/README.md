# Pomra media assets

| Path | |
|------|--|
| `logo/` | SVG mark + wordmark + JPG raster |
| `social/` | OG, LinkedIn, X, avatar, trust, before/after, stories, carousel, thumbs |
| `video/` | short 18s 9:16 · short 12s 1:1 · mid 30s 16:9 · demo 60s |
| `brand-tokens.css` | Colors / fonts |
| `HUMAN_VOICE.md` | Copy that sounds human |
| `COPY_PACK.md` | Paste captions — all channels |
| `GHOURCHIANI_SITE.md` | Blog + projects paste for ghourchiani.ir |

Docs: [`../MEDIA_KIT.md`](../MEDIA_KIT.md) · فارسی: [`../fa/MEDIA_KIT.md`](../fa/MEDIA_KIT.md)  
Site drafts: [`../site-drafts/`](../site-drafts/)

Regenerate from repo root:
```bash
python3 scripts/render_social_stills.py
python3 scripts/render_demo_video.py
python3 scripts/render_launch_pack.py
```

`video/frames/` is a build cache — do not commit.
