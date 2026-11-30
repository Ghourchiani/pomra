# Getting started — platforms, options, extras

Landing pages stay short: [`README.md`](../README.md) · [`README.fa.md`](../README.fa.md).  
This page holds the rest without crowding the first screen.

## Build

```bash
make test && make build
./bin/pomra doctor
./bin/pomra adapters
```

Windows: `powershell -File scripts/build.ps1` — see [`PLATFORM.md`](PLATFORM.md).

Docker (optional):

```bash
docker build -t pomra:local .
docker compose run --rm pomra
```

Live mock SUT (optional):

```bash
make mock-sut &    # default :17913 /pomra/* — override freely
make live-demo
```

Ports, paths, sockets, brokers: [`ENDPOINTS.md`](ENDPOINTS.md) · network policy: [`NETWORK.md`](NETWORK.md).

## Scaffold CI

```bash
./bin/pomra init    # assertions + GitHub Action
```

Also: GitLab / Jenkins under `examples/ci/`. Org workflow: [`ORG.md`](ORG.md).

## Optional knobs (nothing mandatory)

| Area | Options |
|------|---------|
| Providers | generic · stripe · standard_webhooks · paypal · binance_pay · zarinpal / idpay / nextpay |
| Witness | http_json · grpc · sql · graphql · kafka/rabbit snapshot · redis |
| Stimulus | webhook · api · kafka publish bridge |
| Output | JSON · SARIF · HTML score |
| Ops | `--log` · `--alert-webhook` · `--config` · `--lang fa` |
| Locks | `--lock lab` · `--lock prod` |
| Crypto | HMAC / Ed25519 / RSA / AES-GCM / `none` — [`CRYPTO.md`](CRYPTO.md) |

Honest coverage (what is Validated vs Planned): [`SUPPORT_MATRIX.md`](SUPPORT_MATRIX.md) · [`STATUS.md`](STATUS.md).

## Gates beyond unit tests

```bash
make rest-test    # OpenAPI + mock-sut HTTP contracts
make sim          # realistic simulation gate
```

HTTP contracts: [`API_DOCS.md`](API_DOCS.md) · safety: [`SECURITY_CONTROLS.md`](SECURITY_CONTROLS.md).

## Media & launch

Demo video, logos, social stills: [`MEDIA_KIT.md`](MEDIA_KIT.md) · فارسی [`fa/MEDIA_KIT.md`](fa/MEDIA_KIT.md).  
Assets: [`media/`](media/) · upload checklist: [`UPLOAD_GUIDE.md`](UPLOAD_GUIDE.md).

## Stack

Go CLI · Rust crypto · Python/JS authoring SDKs · `examples/` · CI.

Full map: [`INDEX.md`](INDEX.md) · tutorial: [`TUTORIAL.md`](TUTORIAL.md) · CLI: [`CLI.md`](CLI.md).
