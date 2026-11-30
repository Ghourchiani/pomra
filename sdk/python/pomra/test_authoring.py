from pathlib import Path

from pomra.authoring import (
    Assertion,
    Expectation,
    Precondition,
    Stimulus,
    Subject,
    write_assertion,
)


def test_write_assertion(tmp_path: Path):
    a = Assertion(
        scenario="forged",
        subject=Subject("generic", "m1", "pay_1", expected_authoritative_amount=10000, expected_authoritative_currency="IRR"),
        precondition=Precondition("pending", 0),
        expectation=Expectation(0, forbid_success_status=True),
        stimulus=Stimulus(forged=True),
    )
    out = write_assertion(tmp_path / "forged.json", a)
    text = out.read_text()
    assert "pomra.assertion.v0.1" in text
    assert "forged" in text
