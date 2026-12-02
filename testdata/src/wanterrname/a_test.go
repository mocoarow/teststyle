package wanterrname

import (
	"errors"
	"testing"
)

var errX = errors.New("x")

func Test_injected(t *testing.T) {
	tests := []struct {
		name       string
		usecaseErr error
		ok         bool
	}{
		{name: "a"},
		{name: "b", usecaseErr: errX},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { _ = tt })
	}
}
