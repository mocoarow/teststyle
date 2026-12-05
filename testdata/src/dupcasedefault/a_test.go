package dupcasedefault

import "testing"

func Test_first(t *testing.T) {
	_ = len("a")
}

func Test_second(t *testing.T) {
	_ = len("b")
}
