from scenarios import SCENARIOS, evaluate_unverified_credit, list_scenarios


def test_scenarios_non_empty():
    assert len(SCENARIOS) >= 3


def test_list_filter():
    z = list_scenarios("zarinpal")
    assert all(s["provider"] == "zarinpal" for s in z)
    assert len(z) >= 2


def test_unverified_credit_rule():
    assert evaluate_unverified_credit(False, True) == "fail_unverified"
    assert evaluate_unverified_credit(True, True) == "pass"
