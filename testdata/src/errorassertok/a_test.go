package errorassertok

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

var errX = errors.New("x")

type checker struct{}

func (checker) Error(t *testing.T, err error) {}

func Error(t *testing.T, err error) {}

func Test_errorIs(t *testing.T) {
	assert.ErrorIs(t, errX, errX)
	assert.New(t).ErrorIs(errX, errX)
}

func Test_ownError(t *testing.T) {
	Error(t, errX)
	checker{}.Error(t, errX)
}

func fail(t assert.TestingT) { t.Errorf("x") }

func Test_otherErrorf(t *testing.T) {
	fail(t)
	(&assert.CollectT{}).Errorf("x")
}
