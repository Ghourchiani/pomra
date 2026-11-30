---
title: HTTP 200 is not proof of payment — Pomra (Evidence→Verdict CLI)
description: Why webhook 200 ≠ paid, and how a local Evidence→Verdict CLI (Pomra) grades payment controls without becoming a gateway.
lang: en
pubDate: 2026-11-30
tags: [engineering, security, golang, webhooks]
---

Most expensive payment bugs are boring: the webhook returned **HTTP 200**, so the wallet was credited. No second check. No replay guard. No honest “we don’t know yet.”

## Direct answer

[Pomra](/projects/pomra) is a **local** Evidence→Verdict CLI for payment webhooks. It is not a gateway and not SaaS. You run named scenarios; optional witnesses collect evidence; the tool returns PASS / FAIL / INCONCLUSIVE with exit codes `0 / 1 / 2 / 3`. Missing evidence never becomes a silent PASS. The public demo (`pomra wow`) includes an **intentional FAIL** so vanity scores never become the brand.

## The failure mode

1. PSP (or your mock) POSTs a webhook.
2. Handler returns 200 quickly.
3. Downstream credits money.
4. Replay, forged signature, or double-delivery arrives later — and credits again.

Logs look “healthy.” Customers see double balance. Engineers argue about Kafka topics that were never required for the bug to exist.

## What Pomra does instead

- **Evidence first** — assertions and witnesses, not vibes.
- **Verdict second** — PASS / FAIL / INCONCLUSIVE mapped to process exit codes for CI.
- **Optional-first** — Kafka, Redis, gRPC bridges, exporters never block `pomra init`.
- **Human voice** — FAIL demos published on purpose; shoppers never see this CLI.

Dialect helpers exist for common webhook shapes. That is **not** the same as “official PSP partnership.” The honest matrix lives in the repo docs.

## Platforms

Linux, macOS, Windows (CMD + PowerShell), Docker, Kubernetes. Optional crypto catalog and OpenAPI/Postman HTTP contracts ship in-repo (`docs/CRYPTO.md`, `docs/API_DOCS.md`) — still not a hosted API.

## Try / next

```sh
pomra wow
```

- Project: [/projects/pomra](/projects/pomra)
- GitHub: [BTF-Kabir-2020/pomra](https://github.com/BTF-Kabir-2020/pomra)
- Media kit (carousel, short/mid/long video, captions): in-repo `docs/MEDIA_KIT.md`
- Author: [/about](/about) · contact [/contact](/contact)

If you’ve been burned by “200 means paid,” the useful conversation is evidence — not another dashboard that only paints green.
