package wanterrnoerr

import "testing"

func Test_noError(t *testing.T) {
	tests := []struct {
		name    string
		wantErr error
	}{
		{name: "a"},
		{name: "b", wantErr: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { _ = tt })
	}
}
