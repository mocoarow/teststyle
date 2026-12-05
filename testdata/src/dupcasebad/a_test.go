package dupcasebad

import "testing"

func Test_first(t *testing.T) {
	got := len("a")
	if got != 1 {
		t.Fail()
	}
}

func Test_second(t *testing.T) { // want `test Test_second has the same shape as Test_first`
	got := len("bb")
	if got != 2 {
		t.Fail()
	}
}

func Test_third(t *testing.T) { // want `test Test_third has the same shape as Test_first`
	got := len("ccc")
	if got != 3 {
		t.Fail()
	}
}
