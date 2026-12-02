package teststyle_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/teststyle"
)

func Test_DefaultSettings_shouldEnableAllRulesExceptDupCase(t *testing.T) {
	t.Parallel()

	// given
	want := map[string]bool{
		"name":        true,
		"gwt":         true,
		"wanterr":     true,
		"nobranch":    true,
		"errorassert": true,
		"dupcase":     false,
	}

	// when
	s := teststyle.DefaultSettings()

	// then
	enabled := map[string]bool{
		"name":        s.Name.Enabled,
		"gwt":         s.GWT.Enabled,
		"wanterr":     s.WantErr.Enabled,
		"nobranch":    s.NoBranch.Enabled,
		"errorassert": s.ErrorAssert.Enabled,
		"dupcase":     s.DupCase.Enabled,
	}
	assert.Equal(t, want, enabled)
}

func Test_Settings_Validate_shouldReturnErrInvalidSettings_whenPatternIsInvalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		set  func(s *teststyle.Settings)
	}{
		{name: "name is not a regexp", set: func(s *teststyle.Settings) { s.Name.Pattern = "(" }},
		{name: "name is empty", set: func(s *teststyle.Settings) { s.Name.Pattern = "" }},
		{name: "gwt is not a regexp", set: func(s *teststyle.Settings) { s.GWT.Pattern = "(" }},
		{name: "gwt is empty", set: func(s *teststyle.Settings) { s.GWT.Pattern = "" }},
		{name: "wanterr is not a regexp", set: func(s *teststyle.Settings) { s.WantErr.Pattern = "(" }},
		{name: "wanterr is empty", set: func(s *teststyle.Settings) { s.WantErr.Pattern = "" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			s := teststyle.DefaultSettings()
			tt.set(&s)

			// when
			err := s.Validate()

			// then
			require.ErrorIs(t, err, teststyle.ErrInvalidSettings)
		})
	}
}
