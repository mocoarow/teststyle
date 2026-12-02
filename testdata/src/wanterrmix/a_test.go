package wanterrmix

import (
	"errors"
	"testing"
)

var errX = errors.New("x")

func Test_omitted(t *testing.T) {
	tests := []struct {
		name        string
		expectedErr error // want `table field expectedErr mixes success and failure cases`
	}{
		{name: "a"},
		{name: "b", expectedErr: errX},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { _ = tt })
	}
}

func Test_nil(t *testing.T) {
	tests := []struct {
		name    string
		wantErr error // want `table field wantErr mixes success and failure cases`
	}{
		{name: "a", wantErr: nil},
		{name: "b", wantErr: errX},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { _ = tt })
	}
}

func Test_positional(t *testing.T) {
	tests := []struct {
		name      string
		wantError error // want `table field wantError mixes success and failure cases`
	}{
		{"a", nil},
		{"b", errX},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { _ = tt })
	}
}

func Test_pointer(t *testing.T) {
	tests := []*struct {
		name    string
		wantErr error // want `table field wantErr mixes success and failure cases`
	}{
		{name: "a"},
		&struct {
			name    string
			wantErr error
		}{name: "b", wantErr: errX},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { _ = tt })
	}
}
