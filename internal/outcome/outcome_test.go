package outcome

import "testing"

func TestEvaluatePass(t *testing.T) {
	r := Evaluate(3, 9, 9, 10, 13)
	if r.Verdict != Pass || r.ExitCode != 0 {
		t.Fatalf("want PASS, got %+v", r)
	}
}

func TestEvaluateDuplicate(t *testing.T) {
	r := Evaluate(3, 9, 9, 0, 9)
	if r.Verdict != FailDuplicate || r.ExitCode != 2 {
		t.Fatalf("want FAIL_DUPLICATE, got %+v", r)
	}
}

func TestEvaluateLost(t *testing.T) {
	r := Evaluate(3, 3, 3, 0, 1)
	if r.Verdict != FailLost || r.ExitCode != 2 {
		t.Fatalf("want FAIL_LOST, got %+v", r)
	}
}

func TestRunVerifyCmd(t *testing.T) {
	n, err := RunVerifyCmd("echo 42")
	if err != nil || n != 42 {
		t.Fatalf("got %d err=%v", n, err)
	}
}
