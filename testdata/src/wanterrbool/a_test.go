package wanterrbool

import "testing"

func Test_slice(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool // want `table field wantErr mixes success and failure cases`
	}{
		{name: "a", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { _ = tt })
	}
}

func Test_map(t *testing.T) {
	tests := map[string]struct {
		expectErr bool // want `table field expectErr mixes success and failure cases`
	}{
		"a": {expectErr: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) { _ = tt })
	}
}
