package dupcasehelper

import "testing"

func helper(t *testing.T) {
	got := len("a")
	if got != 1 {
		t.Fail()
	}
}

func Test_first(t *testing.T) {
	got := len("a")
	if got != 1 {
		t.Fail()
	}
}
