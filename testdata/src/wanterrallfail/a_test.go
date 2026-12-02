package wanterrallfail

import (
	"errors"
	"testing"
)

var errX = errors.New("x")

func Test_slice(t *testing.T) {
	tests := []struct {
		name    string
		wantErr error
	}{
		{name: "a", wantErr: errX},
		{"b", errX},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { _ = tt })
	}
}

func Test_map(t *testing.T) {
	tests := map[string]struct {
		wantErr error
	}{
		"a": {wantErr: errX},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) { _ = tt })
	}
}
