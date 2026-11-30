# CLI reference

```text
pomra <command> [flags]
```

## Commands
| Command | Purpose |
|---------|---------|
| `explain [--lang fa]` | 1s/3s product explanation |
| `doctor [--lang fa]` | Core vs optional capabilities + advice |
| `capabilities` | Full capability catalog JSON |
| `providers` | Provider registry + status |
| `adapters` | Witness/stimulus catalog |
| `init [--dir DIR] [--force]` | Scaffold assertions + GitHub Action |
| `wow` | Demo alias with scoreboard |
| `demo [--format …] [--log …]` | Instrumentation suite (+ intentional FAIL controls) |
| `scan …` | Run one scenario (offline or live) |
| `sign` / `verify` | HMAC helpers for supported dialects |
| `version` / `help` | Meta |

Support & socials: [`SUPPORT.md`](SUPPORT.md)

## `scan` flags
| Flag | Required? | Notes |
|------|-----------|-------|
| `--scenario NAME` | or assertion-file | forged, replay_after_success, duplicate_initial, concurrent, amount_tamper, verify_api_*, owasp_* |
| `--assertion-file PATH` | or scenario | JSON `pomra.assertion.v0.1` |
| `--behavior …` | no | harness only: buggy_duplicate, accept_forged, … |
| `--provider` | no | default `generic` |
| `--merchant-ref` / `--payment-ref` / `--amount` | no | subject overrides |
| `--witness-url` | live | required for any live mode |
| `--stimulus webhook\|api\|kafka` | no | default `webhook` |
| `--webhook-url` + `--secret` | webhook live | classic signed webhook |
| `--api-url` / `--api-method` | api live | generic REST stimulus |
| `--kafka-publish-url` / `--kafka-topic` | kafka live | customer producer bridge |
| `--witness http_json\|grpc` | no | default `http_json` |
| `--format json\|sarif\|html` | no | default json on stdout; scoreboard on stderr |
| `--config FILE` | no | optional profile JSON |
| `--log` / `--log-file` / `--alert-webhook` / `--log-level` | no | notify bus |
| `--lang fa` | no | messages/help |
| `--allow-private` | no | permit RFC1918 / docker DNS URLs |
| `--allow-weak-secret` | no | secrets shorter than 8 (fixtures) |

Platforms: [`PLATFORM.md`](PLATFORM.md) (Linux · Windows · Docker).

## `sign` / `verify`
```bash
pomra sign   --provider generic|stripe|standard_webhooks|binance_pay|paypal \
                --secret S --body B [--ts UNIX] [--id MSG] [--nonce N] [--allow-weak-secret]
pomra verify --provider generic|stripe|standard_webhooks|binance_pay \
                --secret S --body B --sig SIG [--ts UNIX] [--id MSG] [--nonce N]
```

## Config file
See `examples/config/full.optional.json`. Every field optional; omit file = offline defaults.

## Environment
| Var | Effect |
|-----|--------|
| `NO_COLOR` | disable scoreboard ANSI |
| `TERM=dumb` | treat as no color |
