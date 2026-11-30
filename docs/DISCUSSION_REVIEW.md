# Discussion notes — external review + language debate

## Review scores (external)
| Axis | Score | Takeaway |
|------|-------|----------|
| Idea / problem | ~8.5/10 | Keep building the problem space |
| Architecture (first draft) | ~5.5/10 | Tri-language without roles was wrong |
| AppSec potential | ~9/10 | Behavior matrix is the product |
| OSS capacity | ~8/10 | If delivery is one binary + optional SDK |

## Agreed corrections
1. Soften claims: testing named behaviors ≠ proving full security  
2. Prefer structured witnesses over free shell `verify-cmd`  
3. Assert on **payment_ref**-scoped credits/amounts/status  
4. True concurrency, not only serial repeats  
5. Independent PSP adapters; Iran verify-flow is a feature, not a label  
6. MVP = Generic HMAC matrix before many providers  
7. Spec before more code  

## Language debate (resolved for now)
- **First review impulse:** Go-only v1 (technically sufficient).  
- **Maintainer goal:** attract Go + Rust + Python communities.  
- **Synthesis:** keep three languages **iff** roles are real:
  - Go core (required)
  - Rust security engine that must outgrow HMAC-wrapper or be removed
  - Python optional Scenario SDK (not required to run CLI)

## Open question for next session
Accept `SPEC_v0.1.md` as-is, or edit the behavior matrix / CLI shape first?
