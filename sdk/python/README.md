# Pomra Python SDK (authoring)

Write `pomra.assertion.v0.1` JSON for the Go CLI.

```bash
cd sdk/python
python3 -m venv .venv && .venv/bin/pip install -e ".[dev]"
.venv/bin/pytest -q
```

```python
from pomra.authoring import Assertion, Subject, Precondition, Expectation, Stimulus, write_assertion

a = Assertion(
    scenario="forged",
    subject=Subject("generic", "m1", "pay_1", expected_authoritative_amount=10000, expected_authoritative_currency="IRR"),
    precondition=Precondition("pending", 0),
    expectation=Expectation(expected_delta_credit_count=0, forbid_success_status=True),
    stimulus=Stimulus(forged=True),
)
write_assertion("../../examples/scenarios/out.json", a)
```

Run with CLI:

```bash
pomra scan --assertion-file examples/scenarios/forged.example.json \
  --webhook-url https://sut/webhook --witness-url https://sut/state --secret SECRET
```
