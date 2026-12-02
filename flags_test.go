package teststyle_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mocoarow/teststyle"
)

func Test_NewAnalyzer_shouldRegisterFlag_whenRuleHasSetting(t *testing.T) {
	t.Parallel()

	tests := []string{
		"name.enabled", "name.pattern",
		"gwt.enabled", "gwt.pattern",
		"wanterr.enabled", "wanterr.pattern",
		"nobranch.enabled",
		"errorassert.enabled",
		"dupcase.enabled",
	}
	for _, tt := range tests {
		t.Run(tt, func(t *testing.T) {
			t.Parallel()

			// given
			a := newAnalyzer(t, teststyle.DefaultSettings())

			// when
			f := a.Flags.Lookup(tt)

			// then
			assert.NotNil(t, f)
		})
	}
}
