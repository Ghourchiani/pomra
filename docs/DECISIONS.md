# Decisions Log (Pomra)

## Locked product decisions (do not reopen without cause)

1. **Product:** Payment Security Testing CLI — not a gateway, not “full security proof.”
2. **Languages:** Go core binary · Rust security engine · Python authoring SDK · JS authoring SDK (both SDKs ship in-repo; registry publish later).
3. **Infra:** No mandatory Redis/Kafka/Rabbit/external DB in Core.
4. **Extensibility:** Optional Witness/Stimulus adapters — customer enables what they need (HTTP, SQL, GraphQL, Kafka observe, WordPress/Node examples, …).
5. **Artifacts:** JSON canonical schemas `pomra.*.v0.1`.
6. **Verdicts:** PASS / FAIL / INCONCLUSIVE; missing evidence ≠ PASS.
7. **Scenarios v0.1:** forged, replay_after_success, duplicate_initial, concurrent, amount_tamper.
8. **Exit codes:** 0 / 1 / 2 / 3 (FAIL wins over INCONCLUSIVE → 2).
9. **Provider Complete:** `generic` only until dedicated adapters+tests exist.
10. **Customers:** Language-agnostic CLI; WordPress/JS/Laravel/… integrate via thin `http_json` (or SQL) witness — see `CUSTOMERS.md`.
11. **Legacy kept:** `internal/fire`, `internal/outcome`, `packs/iran` retained but not the path for new features.

## 2026-11-30 — Customer inclusivity
- Added `docs/CUSTOMERS.md`, Node + WordPress witness examples, `sdk/js` planned README.
- Registry lists optional platform adapters as `example`/`planned` without pulling WP/Node into Core.

## 2026-11-30 — Infrastructure
- Standalone CLI; brokers/DBs only as optional observe/connect adapters.
- Documented in `docs/design/INFRASTRUCTURE_v0.1.md` + `ADAPTERS_EXTENSIBILITY_v0.1.md`.

## 2026-11-30 — v0.1 delivery complete
- Live scan path validated (webhook + http_json e2e + mock-sut).
- Optional witnesses implemented: sql, graphql, kafka/rabbit HTTP snapshot, redis RESP GET.
- Authoring: Python pyproject + JS SDK; CI covers go/rust/python/js.
- SPEC accepted & synced to STATUS. Iran/Stripe PSP adapters remain post-v0.1 (not Complete).

## 2026-11-30 — Optional-first monster spine
- Capability catalog + doctor enforce mandatory=false for every cap (test-backed).
- Profiles/config optional; default offline instrumentation.
- Exporters SARIF/HTML opt-in; providers stripe/standard_webhooks/paypal helpers opt-in.
- Kafka/Redis/SQL/GraphQL remain enable-only adapters — never Core deps.

## 2026-11-30 — Gateway coverage honesty + verify_api
- Binance/PayPal Corp procurement = no; optional dialect helpers yes.
- Iran verify_api_skip/ok scenarios catch credit-without-verify bugs.
- End-users of shops unaffected (CI/staging tool, not checkout path).
- `--lang fa` for help/doctor; SUPPORT_MATRIX is source of truth.

## 2026-11-30 — Platforms + planned=0
- Linux / Windows (`scripts/build.ps1`, cross `.exe`) / Docker Compose.
- Shipped optional `grpc` (JSON gateway), `api_stimulus`, `kafka_stimulus` (publish bridge).
- Doctor `planned: 0`. Redis fake-RESP e2e. Woo witness example mapped.

## 2026-11-30 — Accessibility + optional log/alert
- Instant comprehension: `pomra explain` (1s/3s) + role docs EN/FA.
- Optional notify bus: --log / --log-file / --alert-webhook (never mandatory).
- Shopper UX guaranteed unaffected — tool is CI/staging only.

## 2026-11-30 — Viral first-release wow pack
- Pomra Score (0–100) + terminal scoreboard on every demo/scan.
- Shareable HTML score page for PR artifacts / social screenshots.
- `pomra init` scaffolds assertions + GitHub Action; `wow` alias for first impression.
- Still honest: not a Binance-certified product; intentional FAIL controls keep demos credible.

## 2026-11-30 — Validation & security hardening
- Added internal/validate: refs, currency, amounts, stimulus DoS caps, hex sigs, secrets.
- SSRF-ish URL policy (block metadata/private unless --allow-private); redirect+body caps.
- SQL witness: UNION/comments/multi-statement/mutations blocked; require 3 binds.
- GraphQL: mutations/subscriptions rejected. Schema assertion.v0.1 updated with patterns.

## 2026-11-30 — Documentation completeness
- Added docs/INDEX.md hub, EN+FA tutorials, CLI refs, glossary, examples/README.
- Synced SECURITY.md, CONTRIBUTING, DEMO_SCRIPT, providers, AGENTS with current CLI.

## 2026-11-30 — Support / contact section
- Added docs/SUPPORT.md + docs/fa/CONTACT.md from maintainer identity BTF-Kabir-2020 / ghourchiani.ir socials.
- Channels: site, email, GitHub, LinkedIn, X, YouTube Tekoya, Telegram Tekoya + irscript_ai (personal/community only — no employer channel in this repo).
