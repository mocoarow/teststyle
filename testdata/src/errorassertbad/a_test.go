package errorassertbad

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	. "github.com/stretchr/testify/assert"
	a "github.com/stretchr/testify/assert"
)

var errX = errors.New("x")

func Test_func(t *testing.T) {
	assert.Error(t, errX) // want `use assert.ErrorIs instead of assert.Error`
}

func Test_alias(t *testing.T) {
	a.Error(t, errX) // want `use assert.ErrorIs instead of assert.Error`
}

func Test_dot(t *testing.T) {
	Error(t, errX) // want `use assert.ErrorIs instead of assert.Error`
}

func Test_method(t *testing.T) {
	assert.New(t).Error(errX) // want `use assert.ErrorIs instead of assert.Error`
}

func Test_errorf(t *testing.T) {
	assert.Errorf(t, errX, "x") // want `use assert.ErrorIs instead of assert.Errorf`
}

func Test_methodErrorf(t *testing.T) {
	assert.New(t).Errorf(errX, "x") // want `use assert.ErrorIs instead of assert.Errorf`
}

func Test_reference(t *testing.T) {
	var check assert.ErrorAssertionFunc = assert.Error // want `use assert.ErrorIs instead of assert.Error`
	check(t, errX)
}
