# Customers & Platforms — who Pomra serves

Pomra is **language-agnostic at the point of use**.  
Customers run the **Go CLI binary** against their payment callbacks. They do **not** rewrite their store in Go/Rust/Python.

## Principle
| Layer | Must work for |
|-------|----------------|
| Core CLI | Any team that can run a binary in CI or locally |
| Stimulus | Any HTTP(S) webhook/callback URL (WordPress, Node, PHP, Java, …) |
| Witness | Optional adapters — enable only what the customer has |
| Authoring SDKs | Optional convenience (Python + JS) |

## Customer segments

### 1) Node / Next.js / Nest / Express
- **Stimulus:** `webhook` POST to `/api/webhooks/payment` (or similar)
- **Witness:** `http_json` GET that returns credits/status for `payment_ref`
- **Authoring:** CLI flags, JSON files, or `sdk/js`

### 2) WordPress / WooCommerce
- **Stimulus:** payment gateway callback / IPN / webhook URL
- **Witness options (optional):**
  - small MU-plugin or REST route exposing Pomra JSON shape (recommended)
  - `sql` SELECT against order/meta tables in a **test** DB only
- **Authoring:** JSON files or Python SDK; WP admin UI is **out of v0.1 scope**

### 3) PHP (Laravel), Python (Django/FastAPI), Java, Go APIs
- Same pattern: HTTP stimulus + `http_json` or `sql` witness
- No runtime dependency on Pomra libraries inside the app (unless they want instrumentation helpers later)

### 4) Mobile / headless / GraphQL-only backends
- **Witness:** `graphql` adapter querying `pomraState` / `state`
- Stimulus still HTTP unless they expose a GraphQL mutation for test hooks (customer choice)

### 5) Event-driven stacks (Kafka / Rabbit / Redis)
- Pomra does **not** host brokers
- Optional **observe** adapters read the customer’s existing topics/keys
- Optional later **stimulus** can publish into *their* topic

## Minimum viable integration (any stack)
1. Expose (or reuse) a **payment callback URL** on a test environment  
2. Expose a **read-only state URL** returning Pomra `http_json` shape **or** allow SELECT witness on test DB  
3. Run: `pomra scan --scenario duplicate_initial` (instrumentation demo) or live webhook+witness when wired  
4. CI: fail on exit `2` (FAIL) and `3` (INCONCLUSIVE)

## `http_json` witness contract (for every web stack)
`GET {witness_url}?provider=...&merchant_ref=...&payment_ref=...`

```json
{
  "payment_status": "pending|credited|paid|success|failed",
  "credits": [
    { "credit_id": "c1", "amount": 10000, "currency": "IRR" }
  ],
  "processing_complete": true
}
```

WordPress/Node/Laravel should implement **this shape** once; Pomra stays unchanged.

## What we will not force
- Embedding Kafka/Redis/MySQL inside Pomra Core  
- Requiring Python or Rust on the customer machine to *run* scans  
- A WordPress marketplace plugin as a v0.1 blocker  

## Customer DX status
| Item | Status |
|------|--------|
| Go CLI usable by all | Done |
| `http_json` contract documented | Done |
| Example Node / WordPress / mock-sut | Done (`examples/`) |
| JS/TS + Python authoring SDKs | Done (`sdk/`) |
| WooCommerce mapping notes | Done (`docs/woocommerce.md`) |
| GraphQL / SQL / Kafka·Rabbit snapshot / Redis GET | Done (optional adapters) |
| Full WooCommerce marketplace plugin | Post-v0.1 |

## Success criteria for “thinking of all customers”
A JS shop and a WordPress shop can both:
1. keep their existing stack  
2. add only a thin read-only status endpoint (or SQL witness on staging)  
3. run the same `pomra` binary in CI  
without installing Pomra’s Rust/Python toolchains.
