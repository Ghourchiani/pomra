# Infrastructure — FINAL (optional-first)

## Mandatory: **nothing**
| Component | Required? |
|-----------|-----------|
| Kafka / Rabbit / NATS | **No** |
| Redis / BullMQ | **No** |
| Postgres / MySQL / SQLite | **No** |
| GraphQL / gRPC server | **No** |
| PayPal / Stripe cloud | **No** |
| Always-on worker | **No** |

Enforced by `internal/capability` + test `TestNothingMandatory`.

## What runs with zero infra
`pomra doctor` · `pomra demo` · instrumentation scenarios · JSON report.

## Opt-in only
Witness URLs, SQL DSN, GraphQL endpoint, Redis GET, Kafka/Rabbit **snapshot HTTP**, SARIF/HTML, PSP dialects, Python/JS SDKs, FA docs.

## Acceptance
Clean machine, no brokers/DBs: `go test ./...` and `pomra demo` succeed.
