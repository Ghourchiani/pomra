# Stripe dialect fixtures (optional helper)

Pomra ships **Stripe-Signature helpers** (`--provider stripe`) — not a Stripe-complete product.

```bash
BODY='{"id":"evt_1","object":"event"}'
# Build a Stripe-style header locally (see docs/providers.md), then:
pomra verify --provider stripe --secret whsec_test --body "$BODY" --sig "$SIG" --ts "$TS"
```

Sample body: `event.body.json` — for crafting assertions only.
