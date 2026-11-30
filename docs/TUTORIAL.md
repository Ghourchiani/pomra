# Tutorial — from zero to Pomra Score

Time: ~10 minutes. Requires Go toolchain (or a prebuilt `bin/pomra`).

## 0) What you are building
A **local security test** for payment webhooks. Not a gateway. Shoppers never see this tool.

## 1) Build
```bash
cd /root/pomra   # or your clone
make test && make build
./bin/pomra explain
./bin/pomra doctor
```

## 2) Offline wow (no network)
```bash
./bin/pomra wow
```
You should see a **scoreboard**. Exit code **2** is expected: the suite includes intentional buggy controls so FAIL is visible and credible.

Shareable HTML:
```bash
./bin/pomra demo --format html > /tmp/pomra-score.html
# open in browser — screenshot for PR / LinkedIn
```

## 3) Single scenario
```bash
./bin/pomra scan --scenario forged
./bin/pomra scan --scenario concurrent
./bin/pomra scan --scenario verify_api_ok --provider zarinpal
./bin/pomra scan --assertion-file examples/scenarios/duplicate_initial.example.json
```

## 4) Live HTTP (optional)
Terminal A:
```bash
make mock-sut
# listens 127.0.0.1:17913  paths /pomra/*  secret=test-secret
```
Terminal B:
```bash
./bin/pomra scan --scenario duplicate_initial \
  --webhook-url http://127.0.0.1:17913/pomra/webhook \
  --witness-url http://127.0.0.1:17913/pomra/state \
  --secret test-secret \
  --allow-private --allow-weak-secret
```
Expect **PASS** (idempotent mock). Or just: `make live-demo`.

Buggy mode (should FAIL):
```bash
go run ./examples/mock-sut -addr 127.0.0.1:17915 -secret test-secret -buggy &
./bin/pomra scan --scenario duplicate_initial \
  --webhook-url http://127.0.0.1:17915/pomra/webhook \
  --witness-url http://127.0.0.1:17915/pomra/state \
  --secret test-secret --allow-private --allow-weak-secret
```

## 5) Wire your app
1. Verify webhook signatures (`X-Timestamp` + `X-Signature` for `generic`).
2. Expose read-only witness JSON — see [API_CONTRACT](API_CONTRACT.md).
3. Run the same `scan` flags against staging.

Node / WordPress sketches: `examples/node-express/`, `examples/wordpress/`.

## 6) Init into another repo
```bash
./bin/pomra init --dir /path/to/your/app
```
Drops assertions + `.github/workflows/pomra.yml`.

## 7) Optional ops
```bash
./bin/pomra demo --log --log-file /tmp/pt.jsonl
./bin/pomra demo --format sarif
./bin/pomra demo --lang fa
# private lab networks:
#   --allow-private
# short fixture secrets:
#   --allow-weak-secret
```

## 8) Author custom assertions
- Python: `sdk/python/README.md`
- JS: `sdk/js/README.md`
- Schema: `protocols/schema/assertion.v0.1.json`

## Exit codes
| Code | Meaning |
|------|---------|
| 0 | PASS |
| 1 | tool/config/validation |
| 2 | FAIL (security finding) |
| 3 | INCONCLUSIVE (no FAIL; evidence gaps) |

**Rule:** missing evidence ≠ PASS.

Next: [CLI.md](CLI.md) · [SECURITY_CONTROLS.md](SECURITY_CONTROLS.md) · [fa/TUTORIAL.md](fa/TUTORIAL.md)
