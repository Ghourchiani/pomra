# Who uses Pomra — accessibility by role

**1 second:** Payment webhook security testing CLI.  
**3 seconds:** Admin turns options on; Dev runs scans; Shoppers never notice.

| Role | Goal | Comfort path |
|------|------|----------------|
| **Admin / SecOps** | Know posture, get alerts on FAIL | `pomra doctor` · `--alert-webhook` · `--format sarif` · `--config` |
| **Developer** | Fix webhook bugs fast | `pomra demo` · `scan --scenario …` · mock-sut · SDK JSON |
| **Merchant / PM** | Understand risk without infra | `pomra explain` · SUPPORT_MATRIX · FA docs |
| **End customer (shopper)** | Pay without friction | **No Pomra in checkout** — zero UX impact |

## Accessibility checklist
- [x] EN + FA entry docs
- [x] `explain` / `doctor` plain language
- [x] Exit codes documented (0/1/2/3)
- [x] Optional log/alert — never forced
- [x] Color-free HTML report (text + class names, not color-only meaning)
- [x] Config file for non-flag workflows
- [x] Nothing mandatory (Kafka/Redis/DB/PSP)

## Customize everything
See `examples/config/full.optional.json` — every field optional; omit file = offline defaults.
