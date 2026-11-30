# API docs hub (HTTP contracts — not a hosted SaaS API)

Pomra itself is a **local CLI**. There is no public multi-tenant REST server to “Swagger-host.”  
What we publish instead are the **optional HTTP contracts** your app (or `examples/mock-sut`) implements, plus importable tooling.

## Artifacts

| Artifact | Path | Use |
|----------|------|-----|
| OpenAPI 3 | [`openapi/pomra-http.v0.1.yaml`](openapi/pomra-http.v0.1.yaml) | Swagger UI · Stoplight · Insomnia · Postman import |
| Postman collection | [`postman/Pomra.mock-sut.postman_collection.json`](postman/Pomra.mock-sut.postman_collection.json) | Manual + Newman tests (HMAC pre-request) |
| Postman env | [`postman/Pomra.local.postman_environment.json`](postman/Pomra.local.postman_environment.json) | `baseUrl` / `secret` |
| Human contract | [`API_CONTRACT.md`](API_CONTRACT.md) · فارسی [`fa/API.md`](fa/API.md) |
| JSON Schemas | [`../protocols/schema/`](../protocols/schema/) | assertion · evidence · report |
| Crypto algs | [`CRYPTO.md`](CRYPTO.md) | optional sign/encrypt |
| Curl REST tests | `scripts/rest_contract_test.sh` | CI/local without GUI |

## Swagger UI (local, optional)

```bash
# any OpenAPI viewer — example with docker swaggerapi/swagger-ui:
docker run --rm -p 8088:8080 \
  -e SWAGGER_JSON=/openapi.yaml \
  -v "$PWD/docs/openapi/pomra-http.v0.1.yaml:/openapi.yaml:ro" \
  swaggerapi/swagger-ui
# open http://127.0.0.1:8088
```

Or import the YAML into [editor.swagger.io](https://editor.swagger.io).

## Postman / Newman

1. Start mock-sut: `go run ./examples/mock-sut -addr 127.0.0.1:17913 -secret test-secret`  
   (paths default to `/pomra/*`; if port busy, change env `baseUrl`)
2. Import collection + environment from `docs/postman/`
3. Run folder top-to-bottom (tests assert status + JSON shape)

```bash
# headless (optional dependency)
npm i -g newman
newman run docs/postman/Pomra.mock-sut.postman_collection.json \
  -e docs/postman/Pomra.local.postman_environment.json
```

## Curl / make

```bash
make rest-test          # scripts/rest_contract_test.sh
make sim                # includes broader realism; REST is separate focused HTTP
```

## What is intentionally NOT here

- No Swagger for every Go internal package (CLI surface = `pomra --help` + `docs/CLI.md`)
- No cloud “Pomra API keys” product
- GraphQL/gRPC witnesses stay documented as adapters — HTTP JSON shape is the portable contract
