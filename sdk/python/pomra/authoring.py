from __future__ import annotations

import json
from dataclasses import asdict, dataclass, field
from pathlib import Path
from typing import Any


@dataclass
class Subject:
    provider: str
    merchant_ref: str
    payment_ref: str
    account_ref: str | None = None
    event_id: str | None = None
    expected_authoritative_amount: int | None = None
    expected_authoritative_currency: str | None = None


@dataclass
class Precondition:
    payment_state: str  # pending | credited
    existing_credit_count: int


@dataclass
class Expectation:
    expected_delta_credit_count: int
    forbid_success_status: bool = False
    require_success_status: bool = False
    require_completion: bool = True
    amount_check: bool = False


@dataclass
class Stimulus:
    repeat: int = 1
    workers: int = 1
    forged: bool = False
    tamper_amount: int | None = None


@dataclass
class Assertion:
    scenario: str
    subject: Subject
    precondition: Precondition
    expectation: Expectation
    stimulus: Stimulus = field(default_factory=Stimulus)
    observe: dict[str, int] = field(
        default_factory=lambda: {
            "poll_interval_ms": 50,
            "max_wait_ms": 2000,
            "stable_required_reads": 2,
        }
    )
    schema: str = "pomra.assertion.v0.1"

    def to_dict(self) -> dict[str, Any]:
        d = asdict(self)
        # drop nulls
        def clean(x: Any) -> Any:
            if isinstance(x, dict):
                return {k: clean(v) for k, v in x.items() if v is not None}
            if isinstance(x, list):
                return [clean(i) for i in x]
            return x

        return clean(d)


def write_assertion(path: str | Path, assertion: Assertion) -> Path:
    p = Path(path)
    p.parent.mkdir(parents=True, exist_ok=True)
    p.write_text(json.dumps(assertion.to_dict(), indent=2, ensure_ascii=False) + "\n")
    return p
