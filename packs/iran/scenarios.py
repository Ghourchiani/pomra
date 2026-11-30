"""Iran PSP scenario packs — confirm-before-trust + duplicate callback safety.

These are declarative fixtures for Pomra's verify_api provider family.
Year-1 focus: Zarinpal / IDPay / NextPay-style flows where unsigned callbacks
must never be trusted without an outbound verify + amount binding.
"""

from __future__ import annotations

from dataclasses import dataclass, asdict
from typing import Any


@dataclass(frozen=True)
class Scenario:
    id: str
    provider: str
    description: str
    steps: list[dict[str, Any]]
    expect: str  # pass | fail_duplicate | fail_amount_mismatch | fail_unverified


SCENARIOS: list[Scenario] = [
    Scenario(
        id="zarinpal-duplicate-callback",
        provider="zarinpal",
        description="Same Authority delivered twice must credit once after verify",
        steps=[
            {"action": "callback", "authority": "A1", "status": "OK"},
            {"action": "callback", "authority": "A1", "status": "OK"},
            {"action": "verify", "authority": "A1", "amount_from_db": 10000, "code": 100},
        ],
        expect="pass",
    ),
    Scenario(
        id="zarinpal-amount-tamper",
        provider="zarinpal",
        description="Callback amount must not override DB amount at verify time",
        steps=[
            {"action": "callback", "authority": "A2", "status": "OK", "claimed_amount": 999999},
            {"action": "verify", "authority": "A2", "amount_from_db": 10000, "code": 100},
        ],
        expect="fail_amount_mismatch",
    ),
    Scenario(
        id="idpay-unverified-credit",
        provider="idpay",
        description="Crediting from callback alone without /payment/verify is unsafe",
        steps=[
            {"action": "callback", "id": "trx_1", "order_id": "ord_1", "status": 10},
            {"action": "side_effect", "credit": True, "verified": False},
        ],
        expect="fail_unverified",
    ),
    Scenario(
        id="nextpay-race-two-workers",
        provider="nextpay",
        description="Two workers seeing same trans_id must not double settle",
        steps=[
            {"action": "callback", "trans_id": "T1", "parallel_workers": 2},
            {"action": "verify", "trans_id": "T1", "amount": 50000, "code": 0},
        ],
        expect="pass",
    ),
]


def list_scenarios(provider: str | None = None) -> list[dict[str, Any]]:
    out = []
    for s in SCENARIOS:
        if provider and s.provider != provider:
            continue
        out.append(asdict(s))
    return out


def evaluate_unverified_credit(verified: bool, credited: bool) -> str:
    if credited and not verified:
        return "fail_unverified"
    return "pass"
