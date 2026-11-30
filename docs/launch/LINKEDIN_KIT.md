# LinkedIn kit

## Headline (profile)
`Building Pomra — outcome proofs for payment webhooks (Go · Rust · Python)`

## About blurb
I build tools that catch double-credits before customers do. Pomra fires retries/races at your webhook and checks the real ledger side effect — not just HTTP 200. Stack: Go CLI, Rust HMAC core, Python Iran PSP packs.

## Post 1 — problem
Most payment bugs aren’t “card declined”.  
They’re “webhook retried, customer credited twice”.  
HTTP 200 lied. The ledger didn’t.

## Post 2 — demo
I open-sourced Pomra.  
One command replays concurrent callbacks and fails CI if `wallet_credits` jumps too far.  
Go + Rust crypto + Iran verify-flow packs.

## Post 3 — hiring signal
If you process payments in IR/global fintech:  
idempotency isn’t a library call — it’s an invariant with a witness.  
Happy to walk through threat model + tests.
