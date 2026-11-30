# Architecture — optional-first monster spine

> Product: **Payment Security Testing CLI**  
> Law: **mandatory infra = none**. Every broker/DB/PSP/exporter is opt-in.

## Spine
```text
capability.Catalog  →  doctor / capabilities CLI
        │
        ├─ engine (Evidence→Verdict)     always in binary, zero deps
        ├─ stimulus.*                    webhook core; api + kafka publish bridge optional
        ├─ witness.*                     http_json/grpc/sql/graphql/kafka/rabbit/redis — optional
        ├─ provider.*                    generic default; stripe/SW/paypal/binance/Iran dialects optional
        ├─ cryptoalg.*                   none|HMAC|Ed25519|RSA|AES-GCM — all optional (plaintext OK)
        ├─ export.*                      json default; sarif/html optional
        ├─ platform.*                    linux core; macos/windows/docker/k8s optional
        └─ sdk / locale                  python/js/fa optional
```

## Runtime profiles (conceptual — not forced)
| Profile | Needs | Command |
|---------|-------|---------|
| Offline | nothing | `pomra demo` / `pomra wow` |
| Live HTTP | your webhook + witness URL | `scan --webhook-url --witness-url` |
| SQL observe | your DSN | enable sql witness |
| Event-driven | your consumer snapshot URL | kafka/rabbit observe |
| AppSec CI | optional | `--format sarif` |

## Intelligence rules
1. Missing evidence → INCONCLUSIVE (never fake PASS).
2. `pomra doctor` tells what is dormant vs ready — no silent coupling.
3. Catalog entries always `mandatory: false` (enforced by test).
4. Learn from OWASP webhook sheet + Stripe/PayPal/Standard Webhooks dialects without embedding their clouds.

## Layout
```text
cmd/pomra/
internal/{cli,capability,evidence,verdict,scenario,stimulus,witness,provider,export,report,config,validate,i18n,…}
crates/pomra-crypto/          # security engine + fuzz scaffold
sdk/{python,js}/              # optional authoring
examples/                     # mock-sut, node, wordpress, github-action
deploy/kubernetes/            # optional manifests
docs/                         # INDEX · PLATFORM · RELEASE · UPLOAD_GUIDE · media/
packaging/homebrew/           # Formula draft (publish later)
```

## See also
`docs/STATUS.md` · `docs/DECISIONS.md` · `docs/design/`
