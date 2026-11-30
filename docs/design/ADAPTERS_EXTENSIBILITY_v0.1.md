# Extensibility — FINAL

## Principle
**Core stays zero-infra. Connectivity is optional via adapters.**

## Witness adapters (v0.1)

| Adapter | Status | Notes |
|---------|--------|-------|
| `instrumentation` | Complete | In-process demo ledger |
| `http_json` | Complete | Read-only GET |
| `sql` | Complete | SELECT-only; customer driver/DSN |
| `graphql` | Complete | POST query → `pomraState`/`state` |
| `kafka_observe` | Complete | HTTP snapshot from customer's consumer |
| `rabbit_observe` | Complete | HTTP snapshot from customer's consumer |
| `redis_observe` | Complete | RESP GET of witness JSON key |
| `grpc` | Planned | status RPCs |

Stimulus: `webhook_stimulus` Complete. `api_stimulus` / `kafka_stimulus` Planned.

## Rules
1. New protocol = new adapter — no Core rewrite.
2. Missing capability → `INCONCLUSIVE`, never fake PASS.
3. Brokers/DBs are never mandatory Core deps.
4. Kafka/Rabbit observe via customer HTTP snapshot keeps Core free of client libs.

## Customer platforms
See `docs/CUSTOMERS.md`, `docs/woocommerce.md`, `examples/`, `sdk/js`, `sdk/python`.
