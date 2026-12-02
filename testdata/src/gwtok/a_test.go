package gwtok

import "testing"

func Test_lines(t *testing.T) {
	// given
	x := 1

	// when
	y := x

	// then
	_ = y
}

func Test_combined(t *testing.T) {
	// given, when
	x := 1

	// then: x is one
	_ = x
}

func Test_subtest(t *testing.T) {
	t.Run("a", func(t *testing.T) {
		// given / when
		x := 1

		// then
		_ = x
	})
}

func Test_block(t *testing.T) {
	/* given */
	x := 1
	/* when, then */
	_ = x
}

func helper(t *testing.T) {}
