# Pomra

**In one breath:** Pomra is a small **security test tool for online payments**.  
It does **not** take money and is **not** a payment gateway. It checks whether your shop/app can be tricked by fake payment messages, repeats, double wallet credits, and similar tricks — **before** you go live.

```text
╔══════════════════════════════════════════════╗
║           POMRA SCOREBOARD                ║
║  Catch double-credits before production does ║
╚══════════════════════════════════════════════╝
```

| | Plain | For builders |
|--|--|--|
| **1s** | “Will this payment system get fooled?” | Evidence→Verdict CLI for payment **webhooks** |
| **3s** | Green / red / unclear — for your team, not shoppers | forged · replay · race · amount · optional Iran `verify_api` · **zero mandatory infra** · shareable Pomra Score |
| **Not** | A bank, PSP, or checkout app | Not Stripe/Zarinpal Complete · not hosted SaaS |

Plain intro for orgs: [`docs/ORG.md`](docs/ORG.md) · فارسی ساده: [`docs/fa/README.md`](docs/fa/README.md)

![Pomra](https://img.shields.io/badge/Pomra-webhook_truth-1f6f54?style=flat-square)
![Exit](https://img.shields.io/badge/FAIL_exit-2-ff5c5c?style=flat-square)
![Infra](https://img.shields.io/badge/Kafka-optional_never_required-8aa396?style=flat-square)

**Docs hub:** [`docs/INDEX.md`](docs/INDEX.md) · **Tutorial:** [`docs/TUTORIAL.md`](docs/TUTORIAL.md) · **CLI:** [`docs/CLI.md`](docs/CLI.md) · **Support:** [`docs/SUPPORT.md`](docs/SUPPORT.md) · **Platforms:** [`docs/PLATFORM.md`](docs/PLATFORM.md) · **Crypto:** [`docs/CRYPTO.md`](docs/CRYPTO.md) · **API:** [`docs/API_DOCS.md`](docs/API_DOCS.md) · **Upload:** [`docs/UPLOAD_GUIDE.md`](docs/UPLOAD_GUIDE.md) · **Media:** [`docs/MEDIA_KIT.md`](docs/MEDIA_KIT.md)

Maintainer (OSS author, not a company product): [Pouya Ghourchiani](https://ghourchiani.ir) · [GitHub](https://github.com/BTF-Kabir-2020) · [YouTube](https://www.youtube.com/@Tekoya-learn) · [Telegram](https://t.me/Tekoya_Learn) · [Email](mailto:pouya@pouyagh.ir) · voice: [`docs/BRAND_VOICE.md`](docs/BRAND_VOICE.md)

<p align="center">
  <img src="docs/media/social/before-after.jpg" alt="Pomra before/after — HTTP 200 vs Evidence→Verdict" width="720" />
</p>

**Viral pack:** demo video [`docs/media/video/pomra-demo-60s.mp4`](docs/media/video/pomra-demo-60s.mp4) · logos [`docs/media/logo/`](docs/media/logo/) · stills [`docs/media/social/`](docs/media/social/) · human voice [`docs/media/HUMAN_VOICE.md`](docs/media/HUMAN_VOICE.md) · فارسی [`docs/fa/MEDIA_KIT.md`](docs/fa/MEDIA_KIT.md)

## Quick start
```bash
make test && make build
./bin/pomra explain
./bin/pomra wow                          # scoreboard (exit 2 expected — buggy controls)
./bin/pomra demo --format html > score.html
./bin/pomra init                         # assertions + GitHub Action
./bin/pomra crypto list                  # optional algs — plaintext is valid
make rest-test                           # OpenAPI + mock-sut HTTP contracts
make sim                                 # realistic gate (not unit tests alone)
```

Windows:
```powershell
powershell -File scripts/build.ps1
.\bin\pomra.exe wow
```

Docker (optional):
```bash
docker build -t pomra:local .
docker compose run --rm pomra
```

Live (optional):
```bash
make mock-sut &    # default :17913 /pomra/* — override freely
make live-demo
```

## Customize (nothing mandatory)
| | |
|--|--|
| Providers | generic · stripe · standard_webhooks · paypal · binance_pay · zarinpal/idpay/nextpay |
| Witness | http_json · grpc · sql · graphql · kafka/rabbit snapshot · redis |
| Stimulus | webhook · api · kafka publish bridge |
| Output | JSON · SARIF · HTML score |
| Ops | `--log` · `--alert-webhook` · `--config` · `--lang fa` |
| Platforms | Linux · macOS · Windows · Docker — [`docs/PLATFORM.md`](docs/PLATFORM.md) |
| Crypto | optional HMAC / Ed25519 / RSA / AES-GCM / `none` — [`docs/CRYPTO.md`](docs/CRYPTO.md) |
| HTTP contracts | OpenAPI + Postman — [`docs/API_DOCS.md`](docs/API_DOCS.md) |
| Safety | URL/SQL/GQL validation — [`docs/SECURITY_CONTROLS.md`](docs/SECURITY_CONTROLS.md) |

## Stack
Go CLI · Rust crypto · Python/JS authoring · `examples/` · CI

Exit: `0` PASS · `1` config · `2` FAIL · `3` INCONCLUSIVE (missing evidence ≠ PASS)

Truth: [`docs/STATUS.md`](docs/STATUS.md) · Gateways: [`docs/SUPPORT_MATRIX.md`](docs/SUPPORT_MATRIX.md) · CLI: [`docs/CLI.md`](docs/CLI.md)
