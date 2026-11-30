# Security & validation controls (v0.1)

Pomra is a **local testing CLI**. These controls reduce self-DoS / SSRF / injection when operators point it at URLs/SQL.

## Input validation
| Surface | Controls |
|---------|----------|
| Assertion JSON | scenario enum, ref regex, ISO currency, amount bounds, stimulus DoS caps, mutually exclusive status flags |
| JSON Schema | `protocols/schema/assertion.v0.1.json` (patterns + `additionalProperties: false`) |
| Secrets | min length 8 unless `--allow-weak-secret` |
| Signatures | even hex or known header dialects (`t=`, `v1,`) |
| Body size | max 1 MiB |

## Network (optional live / alert)
| Control | Behavior |
|---------|----------|
| Scheme | http/https only |
| Credentials in URL | rejected |
| Cloud metadata | `169.254.169.254` / metadata hosts blocked |
| Private RFC1918 | blocked unless `--allow-private` |
| Scheme lock | optional `--url-scheme https\|http\|any` |
| Allow/deny/ignore lists | optional `pomra policy` / scan flags — see [`NETWORK.md`](NETWORK.md) |
| TLS client | optional `--tls-insecure` / `--tls-ca` via `httpx` |
| Panic / hard failure | CLI + scenario runners recover; worker panics → INCONCLUSIVE; live stimulus errors → INCONCLUSIVE (exit 3), not process death; top-level → exit 1 |
| Loopback | allowed (local mock-sut / CI) |
| Redirects | max 3 |
| Response size | capped |

## SQL witness
SELECT/WITH only · no comments · no `;` multi-statement · **UNION blocked** · mutating keywords blocked · ≥3 `?` binds

## GraphQL witness
No `mutation` / `subscription` · size capped · endpoint URL policy applied

## Redis observe
`host:port` only · key template length/`..` checks

## Still out of scope (honest)
- Full RSA cert pinning for PayPal/Binance webhooks
- Browser XSS (no web UI)
- Guaranteeing customer SUT security — we **test** it, we don’t patch it
