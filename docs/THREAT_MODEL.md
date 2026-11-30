# Threat Model (STRIDE-lite)

Scope: local CLI used by developers/CI against a handler under test.

| Threat | Example | Mitigation |
|--------|---------|------------|
| **Spoofing** | Attacker forges webhook body | HMAC verify; verify_api must call provider verify |
| **Tampering** | Amount changed in callback | Bind amount from **DB**, never from callback alone |
| **Repudiation** | No audit of test runs | JSON report on stdout; CI artifacts |
| **Info disclosure** | Secret in logs | Don't echo secrets; redact in future report pretty-printer |
| **DoS** | Infinite fire loops | Timeouts, bounded repeat/concurrency |
| **Elevation** | Test tool hits prod by mistake | Docs + future `--allow-remote`; prefer ephemeral envs |

## Trust boundaries
1. Operator → CLI (you trust the binary you built)
2. CLI → handler URL (untrusted app under test)
3. CLI → `--verify-cmd` (you trust the witness you configured)
4. Handler → real PSP (out of scope except simulated packs)

## Critical business threat Pomra exists to catch
**Duplicate credit under concurrent retry** — SELECT-then-INSERT races that look fine in unit tests and explode in production.
