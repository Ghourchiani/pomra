# Pomra

**Pomra** is a small local CLI that security-tests **payment webhooks**.

It does **not** take money. It is **not** a bank, PSP, or checkout app.  
It checks whether your shop or app can be fooled by forged callbacks, replays, races, amount tricks, and similar attacks — **before** you go live.

[![CI](https://github.com/BTF-Kabir-2020/pomra/actions/workflows/ci.yml/badge.svg)](https://github.com/BTF-Kabir-2020/pomra/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/BTF-Kabir-2020/pomra?style=flat-square&label=release)](https://github.com/BTF-Kabir-2020/pomra/releases/latest)
[![License](https://img.shields.io/github/license/BTF-Kabir-2020/pomra?style=flat-square)](LICENSE)

<p align="center">
  <img src="docs/media/social/before-after.jpg" alt="Pomra — HTTP 200 vs Evidence→Verdict" width="640" />
</p>

**فارسی:** [`README.fa.md`](README.fa.md)

---

## Install

- **Binaries:** [Releases · v0.1.0](https://github.com/BTF-Kabir-2020/pomra/releases/tag/v0.1.0) (Linux / macOS / Windows + `SHA256SUMS.txt`)
- **Docker:** `docker pull ghcr.io/btf-kabir-2020/pomra:0.1.0` (GitHub Packages / GHCR)
- **From source:** below

Docs stay in this repo — the Wiki is not a second docs home.

## Quick start

```bash
make test && make build
./bin/pomra explain
./bin/pomra wow                 # scoreboard; exit 2 is expected (intentional FAIL)
./bin/pomra demo --format html > score.html
```

Windows:

```powershell
powershell -File scripts/build.ps1
.\bin\pomra.exe wow
```

Nothing else is required. Kafka, Redis, databases, and live PSPs are all optional.

---

## What you get

| Result | Meaning |
|--------|---------|
| **PASS** (exit `0`) | Scenario held under the asserted checks |
| **FAIL** (exit `2`) | Hole found — treat as red |
| **INCONCLUSIVE** (exit `3`) | Missing evidence — **not** a pass |
| Config error (exit `1`) | Bad flags / setup |

Shareable HTML score: `./bin/pomra demo --format html > score.html`

---

## Next steps

| Want | Go here |
|------|---------|
| Hands-on walkthrough | [`docs/TUTORIAL.md`](docs/TUTORIAL.md) |
| Install on every platform + Docker | [`docs/GETTING_STARTED.md`](docs/GETTING_STARTED.md) |
| Full command reference | [`docs/CLI.md`](docs/CLI.md) |
| Org / CI / suites / lab·prod locks | [`docs/ORG.md`](docs/ORG.md) |
| Honest gateway coverage | [`docs/SUPPORT_MATRIX.md`](docs/SUPPORT_MATRIX.md) |
| All docs | [`docs/INDEX.md`](docs/INDEX.md) |

---

## Maintainer

Open-source author (not a company product): [Pouya Ghourchiani](https://ghourchiani.ir) · [GitHub](https://github.com/BTF-Kabir-2020) · [Email](mailto:pouya@pouyagh.ir)

Voice: [`docs/BRAND_VOICE.md`](docs/BRAND_VOICE.md) · Support: [`docs/SUPPORT.md`](docs/SUPPORT.md) · Status: [`docs/STATUS.md`](docs/STATUS.md)
