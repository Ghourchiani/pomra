# Pomra

```text
╔══════════════════════════════════════════════╗
║           POMRA SCOREBOARD                ║
║  Catch double-credits before production does ║
╚══════════════════════════════════════════════╝
```

**1 second:** The CLI that **proves** your payment webhook won’t double-charge.  
**3 seconds:** Forged · replay · race · amount · Iran `verify_api` — one binary, **zero mandatory infra**, shareable **Pomra Score**.

![Pomra](https://img.shields.io/badge/Pomra-webhook_truth-1f6f54?style=flat-square)
![Exit](https://img.shields.io/badge/FAIL_exit-2-ff5c5c?style=flat-square)
![Infra](https://img.shields.io/badge/Kafka-optional_never_required-8aa396?style=flat-square)

**Docs hub:** [`docs/INDEX.md`](docs/INDEX.md) · **Tutorial:** [`docs/TUTORIAL.md`](docs/TUTORIAL.md) · **فارسی:** [`docs/fa/README.md`](docs/fa/README.md) · **Support:** [`docs/SUPPORT.md`](docs/SUPPORT.md) · **Platforms:** [`docs/PLATFORM.md`](docs/PLATFORM.md) · **Media kit:** [`docs/MEDIA_KIT.md`](docs/MEDIA_KIT.md)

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
make mock-sut &    # :18080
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
| Safety | URL/SQL/GQL validation — [`docs/SECURITY_CONTROLS.md`](docs/SECURITY_CONTROLS.md) |

## Stack
Go CLI · Rust crypto · Python/JS authoring · `examples/` · CI

Exit: `0` PASS · `1` config · `2` FAIL · `3` INCONCLUSIVE (missing evidence ≠ PASS)

Truth: [`docs/STATUS.md`](docs/STATUS.md) · Gateways: [`docs/SUPPORT_MATRIX.md`](docs/SUPPORT_MATRIX.md) · CLI: [`docs/CLI.md`](docs/CLI.md)
