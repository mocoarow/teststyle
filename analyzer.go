package teststyle

import (
	"flag"
	"fmt"
	"go/ast"
	"go/types"
	"reflect"

	"golang.org/x/tools/go/analysis"

	"github.com/mocoarow/teststyle/internal/testfunc"
)

// Name is the name of the analyzer.
const Name = "teststyle"

const doc = "report tests that break the test conventions"

// NewAnalyzer returns an analyzer that checks with s. Its flags override s.
func NewAnalyzer(s Settings) (*analysis.Analyzer, error) {
	if err := s.Validate(); err != nil {
		return nil, fmt.Errorf("new analyzer: %w", err)
	}

	r := &runner{settings: s}
	a := &analysis.Analyzer{
		Name:             Name,
		Doc:              doc,
		URL:              "https://github.com/mocoarow/teststyle",
		Flags:            flag.FlagSet{Usage: nil},
		Run:              r.run,
		RunDespiteErrors: false,
		Requires:         nil,
		ResultType:       reflect.TypeFor[struct{}](),
		FactTypes:        nil,
	}
	registerFlags(&a.Flags, &r.settings)

	return a, nil
}

type runner struct {
	settings Settings
}

func (r *runner) run(pass *analysis.Pass) (any, error) {
	// Flags are parsed after NewAnalyzer, so their values are validated here.
	p, err := r.settings.compile()
	if err != nil {
		return nil, fmt.Errorf("validate settings: %w", err)
	}

	reported := map[*types.Var]bool{}

	for _, f := range testfunc.TargetFiles(pass) {
		c := fileContext{pass: pass, file: f, patterns: p, reportedFields: reported}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && testfunc.IsTest(fd, pass.TypesInfo) {
				r.checkTest(c, fd)
			}
		}

		if r.settings.ErrorAssert.Enabled {
			c.checkErrorAssert()
		}

		if r.settings.DupCase.Enabled {
			c.checkDupCase()
		}
	}

	return struct{}{}, nil
}

func (r *runner) checkTest(c fileContext, d *ast.FuncDecl) {
	if r.settings.Name.Enabled {
		c.checkName(d)
	}

	if r.settings.GWT.Enabled {
		c.checkGWT(d)
	}

	if r.settings.WantErr.Enabled {
		c.checkWantErr(d)
	}

	if r.settings.NoBranch.Enabled {
		c.checkNoBranch(d)
	}
}

type fileContext struct {
	pass     *analysis.Pass
	file     *ast.File
	patterns patterns
	// reportedFields is shared by the files of a package so that a row type used by several tables is reported once.
	reportedFields map[*types.Var]bool
}
