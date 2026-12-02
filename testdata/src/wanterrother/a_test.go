package wanterrother

import (
	"testing"

	"wanterrrow"
)

func Test_otherPackageRow(t *testing.T) {
	tests := []wanterrrow.Case{{WantErr: true}}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) { _ = tt })
	}
}
