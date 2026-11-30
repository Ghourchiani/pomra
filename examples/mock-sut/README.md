# mock-sut

Minimal payment SUT for Pomra live demos. **Defaults avoid crowded ports.**

| Knob | Default |
|------|---------|
| `-addr` | `127.0.0.1:17913` (not 3000/8080/18080) |
| `-webhook-path` | `/pomra/webhook` |
| `-state-path` | `/pomra/state` |
| `-api-path` | `/pomra/api` |
| `-unix` | off — unix domain socket listen |

```bash
go run ./examples/mock-sut
go run ./examples/mock-sut -addr 127.0.0.1:19001 -webhook-path /hooks/pay -state-path /hooks/state
go run ./examples/mock-sut -unix /tmp/pomra-mock.sock
# intentional FAIL demos:
go run ./examples/mock-sut -buggy
```

```bash
pomra scan --scenario duplicate_initial \
  --webhook-url http://127.0.0.1:17913/pomra/webhook \
  --witness-url http://127.0.0.1:17913/pomra/state \
  --secret test-secret --allow-private true
```

OpenAPI / Postman / curl: [`../../docs/API_DOCS.md`](../../docs/API_DOCS.md) · `make rest-test`  
Freedom (LB/socket/broker): [`../../docs/ENDPOINTS.md`](../../docs/ENDPOINTS.md)

`make sim` / `rest-test` bind an **ephemeral** free port automatically.
