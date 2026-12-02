package gwtbad

import "testing"

func Test_missingThen(t *testing.T) { // want `test Test_missingThen lacks given, when and then comments in order`
	// given
	x := 1

	// when
	_ = x
}

func Test_reversed(t *testing.T) { // want `test Test_reversed lacks given, when and then comments in order`
	// when
	x := 1

	// given
	_ = x

	// then
}

func Test_whenInDescription(t *testing.T) { // want `test Test_whenInDescription lacks given, when and then comments in order`
	// given: Save must not be called when the input is empty
	x := 1

	// then
	_ = x
}

func Test_none(t *testing.T) {} // want `test Test_none lacks given, when and then comments in order`

// given
// when
// then
func Test_docComment(t *testing.T) {} // want `test Test_docComment lacks given, when and then comments in order`
