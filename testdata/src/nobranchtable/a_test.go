package nobranchtable

import "testing"

func Test_topLevel(t *testing.T) {
	tests := []struct{ name string }{{name: "a"}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { _ = tt })
	}
}

func Test_nested(t *testing.T) {
	t.Run("a", func(t *testing.T) {
		tests := map[string]int{"b": 1}
		for name, tt := range tests {
			t.Run(name, func(t *testing.T) { _ = tt })
		}
	})
}
