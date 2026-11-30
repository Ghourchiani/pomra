# Network policy (optional)

Nothing here is required for offline `demo` / instrumented `scan`. Live targets (webhook, witness, api, kafka bridge) honor SSRF rules always; lists / scheme / TLS / history are **opt-in**.

## SSRF baseline (always on for live URLs)

- Schemes: `http` / `https` only (or lock tighter — below)
- Blocks metadata hosts, link-local, private RFC1918 unless `--allow-private`
- Loopback allowed by default (local mock-sut); disable with `--allow-loopback false`

## Allow / deny / ignore (whitelist · blacklist · skip)

Empty allowlist = all hosts permitted (still subject to SSRF + denylist + ignorelist).

| List | Effect | CLI |
|------|--------|-----|
| Allow (`allow_hosts`) | If non-empty, host must match | `pomra policy allow HOST` · `--allow-host a,b` |
| Deny / ban | Hard block → exit **1** | `pomra policy deny\|ban HOST` · `--deny-host` |
| Ignore | Skip scan → exit **3** INCONCLUSIVE | `pomra policy ignore HOST` · `--ignore-host` |
| Unlock | Remove from denylist | `pomra policy unlock HOST` |

Patterns: exact host, `*.example.com`, or CIDR (`10.0.0.0/8`).

```bash
pomra policy list
pomra policy deny evil.example
pomra policy unlock evil.example
pomra policy check https://pay.example/hook
pomra scan … --deny-host evil.example --allow-host pay.example
```

Persist file: `~/.pomra/policy.json` (or `--policy-file` / `POMRA_POLICY_FILE`).

## URL scheme lock

| Mode | Flag / policy |
|------|----------------|
| `any` (default) | http + https |
| `https` | `--url-scheme https` · `pomra policy set-scheme https` |
| `http` | `--url-scheme http` (local cleartext only) |

## TLS client (live HTTP only)

| Flag | Meaning |
|------|---------|
| `--tls-insecure` | Skip verify (staging / self-signed) |
| `--tls-ca FILE` | Append PEM CA to system pool |

Wired through `internal/httpx` into webhook / api / kafka / witness clients.

## History (JSONL)

Disabled unless `--history-file` or `POMRA_HISTORY_FILE` is set.

```bash
pomra scan … --history-file ~/.pomra/history.jsonl
pomra history --limit 20
pomra history clear --history-file ~/.pomra/history.jsonl
```

## Multi-domain / multi-IP / hybrid fleet

One live `--webhook-url` is fine. For many shops (domains, subdomains, IPs, mix):

```bash
pomra scan --scenario duplicate_initial \
  --targets-file examples/targets/fleet.example.json \
  --targets-parallel 10
```

| Flag | Effect |
|------|--------|
| `--targets-file` | JSON `{"targets":[…]}` · JSON array · or JSONL |
| `--targets-parallel N` | in-process fan-out (1–32; default 1; bare flag → 10) |
| `--target-id ID` | run one entry |
| `--target-index N` | 0-based — for Kubernetes Indexed Jobs |

**Isolation:** if subdomain B is dead / denied / ignored / panics, targets A and C still run. That host becomes `INCONCLUSIVE` (or deny/ignore tag); overall uses normal FAIL > INC > PASS rules across the fleet.

Ban a bad subdomain without stopping the fleet:

```bash
pomra policy deny '*.broken.example'
pomra scan --targets-file fleet.json --targets-parallel 10 --policy-file ~/.pomra/policy.json
```

### Docker / Kubernetes (~10 pods)

| Mode | How |
|------|-----|
| Compose lab | `docker compose -f docker-compose.fleet.yml up --build` |
| One pod, parallel 10 | `deploy/kubernetes/job-scan-fleet.yaml` |
| One pod per target | `deploy/kubernetes/job-scan-fleet-indexed.yaml` (`completions` = N) |
| Local processes | `bash scripts/fleet_scan.sh examples/targets/fleet.example.json` |

### Load balancer (optional)

```bash
docker compose -f docker-compose.lb.yml up --build
# VIP http://127.0.0.1:17914/pomra/*  → mock-sut-a/b (nginx ip_hash)
```

Point any `--webhook-url` / fleet target at your cloud LB / Ingress the same way.

Platform notes: [`PLATFORM.md`](PLATFORM.md) · endpoint freedom: [`ENDPOINTS.md`](ENDPOINTS.md).

## Related

- CLI: [`CLI.md`](CLI.md)
- Endpoints: [`ENDPOINTS.md`](ENDPOINTS.md)
- Security: [`SECURITY_CONTROLS.md`](SECURITY_CONTROLS.md)
- Crypto (separate): [`CRYPTO.md`](CRYPTO.md)
