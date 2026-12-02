package wanterrshared

import "testing"

type namedCase struct {
	name    string
	wantErr bool // want `table field wantErr mixes success and failure cases`
}

func Test_first(t *testing.T) {
	tests := []namedCase{{name: "a"}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { _ = tt })
	}
}

func Test_second(t *testing.T) {
	tests := []namedCase{{name: "a"}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { _ = tt })
	}
}
