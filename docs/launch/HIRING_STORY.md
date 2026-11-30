# Hiring story (STAR)

## Situation
Payment webhooks are at-least-once. Teams test happy paths and still ship double-credits under concurrent retries — especially painful for PSPs and Iran verify-style callbacks.

## Task
Build a portfolio-grade, locally runnable tool that **proves** exactly-once side effects, matches fintech hiring signals (Go/security), and can grow for 2–5 years without becoming a fake gateway.

## Action
- Designed **outcome core** separate from provider dialects
- Implemented Go fire harness + CI exit codes
- Added Rust canonical HMAC with golden tests
- Added Python Iran scenario packs (confirm-before-trust)
- Documented threat model, horizon, and launch kit

## Result
Interviewers can clone, run `make test`, and see FAIL_DUPLICATE vs PASS in seconds — evidence of production-minded payment security, not a tutorial clone.
