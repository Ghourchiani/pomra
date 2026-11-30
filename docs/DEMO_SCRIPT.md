# Demo script (interview / launch / livestream)

## Setup (30s)
```bash
make test && make build
./bin/pomra explain
```

## Hook (10s)
> “HTTP 200 is not proof you didn’t double-credit. Watch the scoreboard.”

```bash
./bin/pomra wow
```
Call out: exit **2** includes intentional buggy controls — credibility, not vanity 100.

## Shareable artifact (15s)
```bash
./bin/pomra demo --format html > /tmp/score.html
```
Open HTML — Pomra Score big number.

## Live path (45s)
```bash
# A
make mock-sut
# B
make live-demo
```
PASS on idempotent mock.

## Iran angle (20s)
```bash
./bin/pomra scan --scenario verify_api_skip --provider zarinpal
# FAIL = credited without verify
./bin/pomra scan --scenario verify_api_ok --provider zarinpal
# PASS = confirm-before-trust
```

## Talking points
1. Missing evidence → INCONCLUSIVE, never PASS  
2. Kafka/Redis never required  
3. Same CLI for Node/WordPress/Laravel — thin witness JSON  
4. `pomra init` drops CI Action for HTML score artifacts  

Persian one-liner: «قبل از پروداکشن، دوبار شارژ شدن را بگیر.»
