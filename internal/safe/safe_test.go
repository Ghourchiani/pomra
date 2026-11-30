package safe

import "testing"

func TestDoRecovers(t *testing.T) {
	err := Do(func() { panic("boom") })
	if err == nil || err.Error() != "panic: boom" {
		t.Fatalf("got %v", err)
	}
	if err := Do(func() {}); err != nil {
		t.Fatal(err)
	}
}

func TestCallRecovers(t *testing.T) {
	n, err := Call(func() int { panic("x") })
	if n != 0 || err == nil {
		t.Fatalf("%d %v", n, err)
	}
	n, err = Call(func() int { return 7 })
	if n != 7 || err != nil {
		t.Fatalf("%d %v", n, err)
	}
}
