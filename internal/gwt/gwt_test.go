package gwt_test

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mocoarow/teststyle/internal/gwt"
)

var defaultMarker = regexp.MustCompile(gwt.DefaultPattern)

func Test_Words_shouldReturnWords_whenLineIsMarker(t *testing.T) {
	t.Parallel()

	tests := []struct {
		text string
		want []string
	}{
		{text: "given", want: []string{"given"}},
		{text: "when, then", want: []string{"when", "then"}},
		{text: "given / when: tt.x", want: []string{"given", "when"}},
		{text: "given, when, then", want: []string{"given", "when", "then"}},
		{text: "when - reload", want: []string{"when"}},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			t.Parallel()

			// given, when
			got := gwt.Words(tt.text, defaultMarker)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_Words_shouldReturnFirstWordOnly_whenDescriptionContainsWord(t *testing.T) {
	t.Parallel()

	// given
	text := "given: Save must not be called when then"

	// when
	got := gwt.Words(text, defaultMarker)

	// then
	assert.Equal(t, []string{"given"}, got)
}

func Test_Words_shouldReturnNil_whenLineIsNotMarker(t *testing.T) {
	t.Parallel()

	tests := []string{"setup", "whenever", "the given value", ""}
	for _, tt := range tests {
		t.Run(tt, func(t *testing.T) {
			t.Parallel()

			// given, when
			got := gwt.Words(tt, defaultMarker)

			// then
			assert.Nil(t, got)
		})
	}
}

func Test_Words_shouldReturnLowercaseWords_whenPatternIgnoresCase(t *testing.T) {
	t.Parallel()

	// given
	marker := regexp.MustCompile(`(?i)^(given|when|then)\b`)

	// when
	got := gwt.Words("Given / When", marker)

	// then
	assert.Equal(t, []string{"given", "when"}, got)
}

func Test_Words_shouldReturnNil_whenMarkerMatchesButNoWordLeads(t *testing.T) {
	t.Parallel()

	// given
	marker := regexp.MustCompile(`^step`)

	// when
	got := gwt.Words("step 1", marker)

	// then
	assert.Nil(t, got)
}

func Test_InOrder_shouldReturnTrue_whenWordsContainGivenWhenThenInOrder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		words []string
	}{
		{name: "exact", words: []string{"given", "when", "then"}},
		{name: "repeated", words: []string{"given", "given", "when", "then", "when", "then"}},
		{name: "extra before", words: []string{"then", "given", "when", "then"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given, when
			got := gwt.InOrder(tt.words)

			// then
			assert.True(t, got)
		})
	}
}

func Test_InOrder_shouldReturnFalse_whenWordIsMissingOrOutOfOrder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		words []string
	}{
		{name: "missing then", words: []string{"given", "when"}},
		{name: "missing given", words: []string{"when", "then"}},
		{name: "reversed", words: []string{"when", "given", "then"}},
		{name: "empty", words: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given, when
			got := gwt.InOrder(tt.words)

			// then
			assert.False(t, got)
		})
	}
}
