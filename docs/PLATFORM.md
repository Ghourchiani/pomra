# Platform support — Linux · macOS · Windows · Docker · Kubernetes

Pomra Core is a **single Go binary**. No broker/DB/K8s required.

| Surface | How |
|---------|-----|
| **macOS** (Intel + Apple Silicon) | Native: `make build` / `bash scripts/build.sh` → `./bin/pomra`. Release also ships `pomra-*-darwin-amd64` and `pomra-*-darwin-arm64`. |
| **Linux / WSL** | `make build` → `./bin/pomra` · or `bash scripts/build.sh` |
| **Windows PowerShell** | `powershell -File scripts/build.ps1` → `.\bin\pomra.exe` |
| **Windows CMD** | `scripts\build.bat` → `bin\pomra.exe` |
| **Docker** | `docker build -t pomra:local .` · `docker compose run --rm pomra` |
| **Kubernetes** | `deploy/kubernetes/` (optional Job/Deployment) |
| **Cross** | `make cross` → linux/windows/darwin under `bin/` |

## Windows: PowerShell vs CMD vs Terminal

| Shell | Build | Run |
|-------|-------|-----|
| **CMD** (`cmd.exe`) | `scripts\build.bat` | `bin\pomra.exe wow` |
| **PowerShell** | `powershell -File scripts\build.ps1` | `.\bin\pomra.exe wow` |
| **Windows Terminal** | either of the above | same `.exe` |

Do **not** paste Linux paths (`./bin/pomra`) into CMD. Use `bin\pomra.exe` or `.\bin\pomra.exe`.

`make` is optional on Windows — Go SDK + the `.bat` / `.ps1` scripts are enough.

## Quick checks
```bash
# Linux / macOS / WSL
make build && ./bin/pomra doctor && ./bin/pomra wow
# Realistic sim (live HTTP on a free port — not unit tests alone):
make sim
```

> Note: default mock port `:18080` may already be taken on shared hosts. `scripts/simulate_real.sh` picks a free port automatically.

```bat
REM Windows CMD
scripts\build.bat
bin\pomra.exe doctor
bin\pomra.exe wow
```

```powershell
# Windows PowerShell
powershell -File scripts\build.ps1
.\bin\pomra.exe doctor
.\bin\pomra.exe wow
```

```bash
# Docker
docker build -t pomra:local .
docker compose run --rm pomra

# Kubernetes (optional lab)
kubectl apply -k deploy/kubernetes/
kubectl -n pomra logs job/pomra-demo
```

## Live flags (all platforms)
| Stimulus | Flags |
|----------|-------|
| webhook (default) | `--webhook-url` + `--witness-url` + `--secret` |
| api | `--stimulus api --api-url URL --witness-url URL` |
| kafka bridge | `--stimulus kafka --kafka-publish-url URL --witness-url URL` |

| Witness | Flags |
|---------|-------|
| http_json (default) | `--witness http_json --witness-url` |
| grpc JSON gateway | `--witness grpc --witness-url` |

Use `--allow-private true` for loopback / docker DNS / in-cluster names.

## Honest limits
- gRPC witness = customer JSON gateway (no grpc dep in Core).
- Kafka stimulus = customer HTTP producer bridge (never dial brokers).
- K8s/Docker are **optional DX** — Core runs as a local CLI anywhere Go builds.
