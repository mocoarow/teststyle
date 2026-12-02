package wanterrnested

import "testing"

func Test_nested(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		tests := []struct {
			name    string
			wantErr bool // want `table field wantErr mixes success and failure cases`
		}{
			{name: "a"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) { _ = tt })
		}
	})
}
