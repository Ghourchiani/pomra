# Endpoints freedom (ports · paths · URLs · sockets · brokers · LB)

Pomra never owns your network. Live mode only needs **URLs you choose**. Lab defaults are intentionally quiet.

## Lab defaults (non-crowded)

| What | Default | Why |
|------|---------|-----|
| Mock listen | `127.0.0.1:17913` | Avoids `3000` / `8080` / `8000` / `5000` / `18080` |
| Webhook path | `/pomra/webhook` | Namespaced; less collision on shared hosts |
| Witness path | `/pomra/state` | Same |
| API demo path | `/pomra/api` | For `--stimulus api` |
| LB VIP (optional) | `127.0.0.1:17914` | `docker-compose.lb.yml` |

Override everything — defaults are hints only.

## How to override (flags win over env over config)

```bash
# Flags
pomra scan --scenario duplicate_initial \
  --webhook-url https://pay.example/hooks/custom \
  --witness-url https://pay.example/internal/pomra-state \
  --api-url https://pay.example/v2/ingest \
  --kafka-publish-url https://bridge.example/produce \
  --kafka-topic payments.stimulus \
  --unix-socket /var/run/pomra-sidecar.sock \
  --secret "$SECRET"

# Env (optional convenience)
export POMRA_WEBHOOK_URL=...
export POMRA_WITNESS_URL=...
export POMRA_API_URL=...
export POMRA_KAFKA_PUBLISH_URL=...
export POMRA_KAFKA_TOPIC=...
export POMRA_UNIX_SOCKET=/tmp/pomra-mock.sock
export POMRA_SECRET=...
export POMRA_ALLOW_PRIVATE=true
export POMRA_MOCK_ADDR=127.0.0.1:19001   # mock-sut only
export POMRA_MOCK_PORT=19001             # compose port map
export POMRA_LB_PORT=19002

# Config JSON
pomra scan --config examples/config/full.optional.json
```

## mock-sut knobs

```bash
go run ./examples/mock-sut \
  -addr 127.0.0.1:19001 \
  -webhook-path /hooks/pay \
  -state-path /hooks/state \
  -api-path /hooks/api \
  -secret test-secret

# Unix domain socket (Pomra side: --unix-socket + http://127.0.0.1/…)
go run ./examples/mock-sut -unix /tmp/pomra-mock.sock
pomra scan … \
  --webhook-url http://127.0.0.1/pomra/webhook \
  --witness-url http://127.0.0.1/pomra/state \
  --unix-socket /tmp/pomra-mock.sock \
  --secret test-secret --allow-private true
```

## WebSocket / message brokers

Pomra Core does **not** dial Kafka/Rabbit/NATS/WS brokers directly (optional-first).

| Need | Pattern |
|------|---------|
| Kafka / Rabbit / NATS | Your HTTP (or gRPC-JSON) **bridge** URL via `--kafka-publish-url` / witness snapshot URL |
| WebSocket SUT | Terminate WS in your sidecar; expose HTTP webhook/witness paths Pomra can call |
| Unix socket sidecar | `--unix-socket` + `http://127.0.0.1/<your-path>` |

## Load balancer (optional)

```bash
docker compose -f docker-compose.lb.yml up --build
# Pomra → http://127.0.0.1:17914/pomra/webhook|state  (nginx ip_hash → mock-sut-a/b)
```

Or point `--webhook-url` / fleet targets at **your** cloud LB / Ingress / Traefik — same as any HTTPS URL.

Fleet + LB notes: [`NETWORK.md`](NETWORK.md) · platforms: [`PLATFORM.md`](PLATFORM.md).
