package nobranchsubtest

import "testing"

func Test_closure(t *testing.T) {
	t.Run("a", func(t *testing.T) {
		if t.Name() == "" { // want `test has if statement`
			t.Fail()
		}
	})
}

func Test_tableBody(t *testing.T) {
	tests := []struct{ name string }{{name: "a"}}
	for _, tt := range tests {
		if tt.name == "" { // want `test has if statement`
			continue
		}
		t.Run(tt.name, func(t *testing.T) { _ = tt })
	}
}
