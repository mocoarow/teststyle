package teststyle_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mocoarow/teststyle"
)

func disabled() teststyle.Settings {
	s := teststyle.DefaultSettings()
	s.Name.Enabled = false
	s.GWT.Enabled = false
	s.WantErr.Enabled = false
	s.NoBranch.Enabled = false
	s.ErrorAssert.Enabled = false
	s.DupCase.Enabled = false

	return s
}

func only(enable func(s *teststyle.Settings)) teststyle.Settings {
	s := disabled()
	enable(&s)

	return s
}

func enableName(s *teststyle.Settings) { s.Name.Enabled = true }

func newAnalyzer(t *testing.T, s teststyle.Settings) *analysis.Analyzer {
	t.Helper()

	a, err := teststyle.NewAnalyzer(s)
	require.NoError(t, err)

	return a
}

func runAnalyzer(t *testing.T, a *analysis.Analyzer, pkg string) {
	t.Helper()

	analysistest.Run(t, analysistest.TestData(), a, pkg)
}

func Test_NewAnalyzer_shouldReturnErrInvalidSettings_whenPatternIsInvalid(t *testing.T) {
	t.Parallel()

	// given
	s := teststyle.DefaultSettings()
	s.Name.Pattern = "("

	// when
	_, err := teststyle.NewAnalyzer(s)

	// then
	require.ErrorIs(t, err, teststyle.ErrInvalidSettings)
}

func Test_NewAnalyzer_shouldReportName_whenNameDoesNotMatch(t *testing.T) {
	t.Parallel()

	// given
	a := newAnalyzer(t, only(enableName))

	// when, then
	runAnalyzer(t, a, "namebad")
}

func Test_NewAnalyzer_shouldNotReportName_whenNameMatches(t *testing.T) {
	t.Parallel()

	// given
	a := newAnalyzer(t, only(enableName))

	// when, then
	runAnalyzer(t, a, "nameok")
}

func Test_NewAnalyzer_shouldNotReportName_whenFuncIsNotTest(t *testing.T) {
	t.Parallel()

	// given
	a := newAnalyzer(t, only(enableName))

	// when, then
	runAnalyzer(t, a, "namenottest")
}

func Test_NewAnalyzer_shouldNotReportName_whenFileIsGenerated(t *testing.T) {
	t.Parallel()

	// given
	a := newAnalyzer(t, only(enableName))

	// when, then
	runAnalyzer(t, a, "generated")
}

func Test_NewAnalyzer_shouldNotReportName_whenDisabled(t *testing.T) {
	t.Parallel()

	// given
	a := newAnalyzer(t, disabled())

	// when, then
	runAnalyzer(t, a, "namedisabled")
}

func Test_NewAnalyzer_shouldApplyFlag_whenPatternFlagIsSet(t *testing.T) {
	t.Parallel()

	// given
	a := newAnalyzer(t, only(enableName))
	require.NoError(t, a.Flags.Set("name.pattern", "^Test[A-Z]"))

	// when, then
	runAnalyzer(t, a, "nameflag")
}

func Test_Analyzer_Run_shouldReturnErrInvalidSettings_whenPatternFlagIsInvalid(t *testing.T) {
	t.Parallel()

	// given
	a := newAnalyzer(t, only(enableName))
	require.NoError(t, a.Flags.Set("name.pattern", "("))
	pass := &analysis.Pass{Analyzer: a}

	// when
	_, err := a.Run(pass)

	// then
	require.ErrorIs(t, err, teststyle.ErrInvalidSettings)
}
