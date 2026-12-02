package nobranchfunclit

import "testing"

func Test_defer(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fail()
		}
	}()
}

func Test_cleanup(t *testing.T) {
	t.Cleanup(func() {
		for i := 0; i < 1; i++ {
			_ = i
		}
	})
}

func Test_handler(t *testing.T) {
	handle := func(s string) string {
		switch s {
		case "":
			return "empty"
		}

		return s
	}
	_ = handle("a")
}
