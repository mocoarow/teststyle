package teststyle

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/mocoarow/teststyle/internal/gwt"
)

// ErrInvalidSettings is returned when settings contain invalid values.
var ErrInvalidSettings = errors.New("invalid settings")

// Rule switches one check.
type Rule struct {
	Enabled bool
}

// PatternRule is a Rule that matches names or comments with a regular expression.
type PatternRule struct {
	Rule

	Pattern string
}

// Settings holds the rules for all checks.
type Settings struct {
	Name        PatternRule
	GWT         PatternRule
	WantErr     PatternRule
	NoBranch    Rule
	ErrorAssert Rule
	DupCase     Rule
}

const (
	keyName        = "name"
	keyGWT         = "gwt"
	keyWantErr     = "wanterr"
	keyNoBranch    = "nobranch"
	keyErrorAssert = "errorassert"
	keyDupCase     = "dupcase"

	keyEnabled = "enabled"
	keyPattern = "pattern"
)

const (
	defaultNamePattern    = `^Test_[A-Za-z0-9]+(_[A-Za-z0-9]+)?_should[A-Z][A-Za-z0-9]*(_when[A-Z][A-Za-z0-9]*)?$`
	defaultGWTPattern     = gwt.DefaultPattern
	defaultWantErrPattern = `^(want|expect(ed)?)Err(or)?$`
)

// DefaultSettings returns the settings used when nothing is configured.
func DefaultSettings() Settings {
	return Settings{
		Name:        PatternRule{Rule: Rule{Enabled: true}, Pattern: defaultNamePattern},
		GWT:         PatternRule{Rule: Rule{Enabled: true}, Pattern: defaultGWTPattern},
		WantErr:     PatternRule{Rule: Rule{Enabled: true}, Pattern: defaultWantErrPattern},
		NoBranch:    Rule{Enabled: true},
		ErrorAssert: Rule{Enabled: true},
		DupCase:     Rule{Enabled: false},
	}
}

// Validate returns an error wrapping ErrInvalidSettings if any pattern, enabled or not, is empty or invalid.
func (s Settings) Validate() error {
	_, err := s.compile()

	return err
}

type patterns struct {
	name    *regexp.Regexp
	gwt     *regexp.Regexp
	wantErr *regexp.Regexp
}

func (s Settings) compile() (patterns, error) {
	name, err := s.Name.compile(keyName)
	if err != nil {
		return patterns{}, err
	}

	gwt, err := s.GWT.compile(keyGWT)
	if err != nil {
		return patterns{}, err
	}

	wantErr, err := s.WantErr.compile(keyWantErr)
	if err != nil {
		return patterns{}, err
	}

	return patterns{name: name, gwt: gwt, wantErr: wantErr}, nil
}

// compile rejects an empty pattern because it matches everything.
func (r PatternRule) compile(key string) (*regexp.Regexp, error) {
	if r.Pattern == "" {
		return nil, fmt.Errorf("%w: %s.%s must not be empty", ErrInvalidSettings, key, keyPattern)
	}

	re, err := regexp.Compile(r.Pattern)
	if err != nil {
		return nil, fmt.Errorf("%w: %s.%s: %w", ErrInvalidSettings, key, keyPattern, err)
	}

	return re, nil
}
