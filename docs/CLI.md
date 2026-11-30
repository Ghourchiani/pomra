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
| `crypto list` | Optional sign/encrypt algorithms (`none` is valid) |
| `init [--dir DIR] [--force]` | Scaffold assertions + GitHub Action |
| `wow` | Demo alias with scoreboard |
| `demo [--format …] [--log …]` | Instrumentation suite (+ intentional FAIL controls) |
| `scan …` | Run one scenario (offline or live) |
| `sign` / `verify` | Provider dialects **or** `--alg` (HMAC / Ed25519 / RSA) |
| `encrypt` / `decrypt` | Optional body crypto (`aes-256-gcm` \| `none`) |
| `policy …` | Allow/deny/ignore/unlock/check + scheme lock (opt-in) |
| `history` / `history clear` | Optional JSONL run log |
| `report summarize` | Compliance one-pager (text/md/json) |
| `diff` | Regression diff between two report JSON files |
| `version` / `help` | Meta |

Support: [`SUPPORT.md`](SUPPORT.md) · Org: [`ORG.md`](ORG.md) · Crypto: [`CRYPTO.md`](CRYPTO.md) · Network: [`NETWORK.md`](NETWORK.md) · Endpoints: [`ENDPOINTS.md`](ENDPOINTS.md) · API: [`API_DOCS.md`](API_DOCS.md)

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
| `--url-scheme any\|https\|http` | no | lock live target schemes |
| `--allow-host` / `--deny-host` / `--ignore-host` | no | CSV host patterns (overlay policy file) |
| `--policy-file PATH` | no | load/save allow·deny·ignore + scheme |
| `--tls-insecure` / `--tls-ca FILE` | no | live TLS client overrides |
| `--history-file PATH` | no | append JSONL run records |
| `--targets-file PATH` | no | multi-domain/IP fleet JSON/JSONL |
| `--targets-parallel N` | no | in-process concurrency (max 32) |
| `--target-id` / `--target-index` | no | run one fleet entry (K8s Indexed) |
| `--unix-socket PATH` | no | dial unix socket (URLs stay `http://127.0.0.1/…`) |
| `--suite-file PATH` | no | named multi-assertion suite (`pomra.suite.v0.1`) |
| `--lock lab\|prod` | no | safety rails (prod → https, no weak/tls-insecure/private) |

Platforms: [`PLATFORM.md`](PLATFORM.md) · Network: [`NETWORK.md`](NETWORK.md) · Endpoints: [`ENDPOINTS.md`](ENDPOINTS.md) · Org: [`ORG.md`](ORG.md).

## `sign` / `verify` / crypto
```bash
# Provider dialects (default path)
pomra sign   --provider generic|stripe|standard_webhooks|binance_pay|paypal \
                --secret S --body B [--ts UNIX] [--id MSG] [--nonce N] [--allow-weak-secret]
pomra verify --provider generic|stripe|standard_webhooks|binance_pay \
                --secret S --body B --sig SIG [--ts UNIX] [--id MSG] [--nonce N]

# Algorithm-first (any stack) — see CRYPTO.md
pomra crypto list
pomra sign   --alg hmac-sha256|hmac-sha512|hmac-sha1|ed25519|rsa-sha256 …
pomra verify --alg … --sig …
pomra encrypt --alg aes-256-gcm|none --key K --body B [--allow-weak-key]
pomra decrypt --alg aes-256-gcm|none --key K --body ENVELOPE
```

## Local gates (not unit tests alone)
```bash
make rest-test   # OpenAPI + mock-sut HTTP contracts (curl)
make sim         # realistic build/live/docker/crypto gate
```

## Config file
See `examples/config/full.optional.json`. Every field optional; omit file = offline defaults.

## `policy` / `history` / `report` / `diff` / suite
```bash
pomra policy list
pomra policy allow pay.example
pomra policy deny|ban evil.example
pomra history --limit 20

pomra scan --suite-file examples/suites/ci-core.suite.json --format json > report.json
pomra report summarize --file report.json --format md
pomra diff --a baseline.json --b report.json

pomra scan --lock lab --scenario forged
pomra scan --lock prod --webhook-url https://… --witness-url https://… --secret …
```

## Environment
| Var | Effect |
|-----|--------|
| `NO_COLOR` | disable scoreboard ANSI |
| `TERM=dumb` | treat as no color |
| `POMRA_POLICY_FILE` | default policy JSON path |
| `POMRA_HISTORY_FILE` | enable JSONL history (empty = off) |
| `POMRA_WEBHOOK_URL` / `POMRA_WITNESS_URL` / `POMRA_API_URL` | live URLs if flags omitted |
| `POMRA_UNIX_SOCKET` / `POMRA_SECRET` / `POMRA_KAFKA_*` | same |
| `POMRA_MOCK_PORT` / `POMRA_LB_PORT` | compose lab ports (default 17913 / 17914) |
