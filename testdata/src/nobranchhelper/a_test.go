package nobranchhelper

import "testing"

func check(t *testing.T, s string) {
	t.Helper()

	if s == "" {
		t.Fail()
	}
}

func Test_helper(t *testing.T) {
	check(t, "a")
}
