package dupcasediff

import "testing"

func Test_first(t *testing.T) {
	got := len("a")
	if got != 1 {
		t.Fail()
	}
}

func Test_other(t *testing.T) {
	got := len("a")
	if got == 1 {
		t.Fail()
	}
}
