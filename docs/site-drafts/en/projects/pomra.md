---
title: Pomra
description: Local Evidence→Verdict CLI for payment webhooks — not a gateway. Optional-first. Intentional FAIL demos. Exit 0/1/2/3.
lang: en
permalink: /projects/pomra
stack: ["Go", "Rust", "CLI", "Webhooks", "Docker", "OpenAPI"]
updatedDate: 2026-11-30
---

Pomra is a **local** CLI that turns payment-webhook chaos into **Evidence → Verdict**. Named scenarios collect evidence through optional witnesses; the tool returns PASS, FAIL, or INCONCLUSIVE with exit codes `0 / 1 / 2 / 3`.

It is **not** a payment gateway, **not** hosted SaaS, and **not** a PSP partnership badge. Kafka, Redis, gRPC, and exporters stay optional — they never block `pomra init` or `pomra wow`.

## Direct answer

One binary on your machine. You run scenarios (forgery, replay, double-credit, amount drift, concurrent race). Witnesses observe HTTP, SQL (SELECT-only), GraphQL, Kafka/Rabbit snapshots, Redis GET, and more — only if you opt in. Missing evidence becomes **INCONCLUSIVE**, never a silent PASS. The public demo (`pomra wow`) **intentionally fails** a buggy control so vanity “100/100” never becomes the brand.

## What it tests

- **Forgery / signature** — wrong or missing HMAC fails closed where evidence exists.
- **Replay** — reused delivery IDs or payloads should not credit twice.
- **Duplicate credit** — same payment, multiple wallet writes.
- **Amount drift** — ledger amount ≠ webhook amount.
- **Concurrency** — race-shaped double application.
- **Dialect helpers** — scenario packs for common webhook shapes (honest matrix in docs — not “we’re official partners”).

## Platforms

Linux, **macOS** (Intel + Apple Silicon), Windows (CMD + PowerShell), Docker, and Kubernetes manifests under `deploy/`. See `docs/PLATFORM.md`.

## Optional crypto & HTTP docs

Plaintext webhooks are fine. Optional algs (HMAC / Ed25519 / RSA / AES-GCM) via `pomra crypto list` — `docs/CRYPTO.md`.  
OpenAPI + Postman for webhook/witness contracts: `docs/API_DOCS.md` (CLI is not a hosted SaaS API).

## Honest limits

- Not a PCI auditor substitute. Not Binance/PayPal/Zarinpal Complete.
- Provider coverage is a **support matrix**, not a certification.
- Optional adapters can be wrong if *your* wiring is wrong — Pomra grades evidence you feed it.
- Shoppers never see this tool; it is for engineers who own the ledger.

## Try

```sh
pomra wow      # scoreboard; exit 2 expected on buggy control
pomra doctor   # planned: 0
```

## Links

- GitHub: [BTF-Kabir-2020/pomra](https://github.com/BTF-Kabir-2020/pomra)
- Docs index: repo `docs/INDEX.md`
- Media kit (stills + video + captions): `docs/MEDIA_KIT.md` · `docs/media/COPY_PACK.md`
- Support / contact: [ghourchiani.ir/contact](/contact) · [about](/about)
- Related: [Wireglass](/projects/wireglass) (connection evidence) · [aurum-rs](/projects/aurum-rs) (local finance tooling)
