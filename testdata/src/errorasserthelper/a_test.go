package errorasserthelper

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkFailed(t *testing.T, err error) {
	t.Helper()

	assert.Error(t, err) // want `use assert.ErrorIs instead of assert.Error`
}
