# 2–5 Year Horizon

## What will still be true
- Networks retry. Providers promise **at-least-once**, not exactly-once.
- Money / entitlement side effects must be **exactly-once**.
- Teams will keep shipping handlers that return 200 and still double-apply.
- Local CI probes beat “we’ll catch it in prod”.

## What will change
- More event buses, more agents initiating payments
- More provider dialects (still plug into `Kind`)
- Stronger demand for SARIF/OTLP evidence packs in AppSec pipelines

## Strategic bet
Own the **outcome proof** layer, not the gateway.
Gateways consolidate; **truth probes** stay complementary — like unit tests next to frameworks.

## Kill criteria (honest)
Reconsider the project if, by year 3:
1. Stripe/Svix/Hookdeck ship an open local side-effect witness that everyone standardizes on, **and**
2. Iran verify_api flows are covered by the same standard, **and**
3. Nobody asks for race/concurrency proofs anymore

Until then, Pomra’s seam (`outcome` + provider packs) remains the durable asset.

## Roadmap alignment
See [`../ROADMAP.md`](../ROADMAP.md): Y1 payments · Y2 more providers/SARIF · Y3 agent/MCP payment probes.
