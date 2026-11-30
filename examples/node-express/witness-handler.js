/**
 * Example Express witness for Pomra (http_json adapter).
 * Drop into any Node app — does NOT require Pomra npm packages.
 *
 * GET /pomra/state?provider=&merchant_ref=&payment_ref=
 */
const express = require("express");
const app = express();

// Replace with your real ledger lookup (DB/ORM). This is a stub shape only.
async function loadPaymentState({ provider, merchant_ref, payment_ref }) {
  return {
    payment_status: "pending",
    credits: [],
    processing_complete: false,
    // Example when credited:
    // payment_status: "credited",
    // credits: [{ credit_id: "c1", amount: 10000, currency: "IRR" }],
    // processing_complete: true,
  };
}

app.get("/pomra/state", async (req, res) => {
  const provider = String(req.query.provider || "");
  const merchant_ref = String(req.query.merchant_ref || "");
  const payment_ref = String(req.query.payment_ref || "");
  if (!provider || !merchant_ref || !payment_ref) {
    return res.status(400).json({ error: "provider, merchant_ref, payment_ref required" });
  }
  const state = await loadPaymentState({ provider, merchant_ref, payment_ref });
  res.json(state);
});

app.listen(3099, () => console.log("Pomra witness example on :3099"));
