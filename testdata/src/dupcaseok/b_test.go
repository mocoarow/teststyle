package dupcaseok

import "testing"

func Test_otherFile(t *testing.T) {
	got := len("b")
	if got != 2 {
		t.Fail()
	}
}
