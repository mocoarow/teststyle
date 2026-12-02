package testfunc

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

const (
	testPrefix  = "Test"
	testingPath = "testing"
	testingT    = "T"
)

// TargetFiles returns the _test.go files of the package that are not generated.
func TargetFiles(pass *analysis.Pass) []*ast.File {
	files := make([]*ast.File, 0, len(pass.Files))
	for _, f := range pass.Files {
		name := pass.Fset.File(f.Pos()).Name()
		if strings.HasSuffix(name, "_test.go") && !ast.IsGenerated(f) {
			files = append(files, f)
		}
	}

	return files
}

// IsTest reports whether d is a test function that go test runs: func TestXxx(t *testing.T).
func IsTest(d *ast.FuncDecl, info *types.Info) bool {
	if d.Recv != nil {
		return false
	}

	rest, ok := strings.CutPrefix(d.Name.Name, testPrefix)
	if !ok {
		return false
	}

	if first, _ := utf8.DecodeRuneInString(rest); unicode.IsLower(first) {
		return false
	}

	params := d.Type.Params.List
	if len(params) != 1 || len(params[0].Names) > 1 {
		return false
	}

	return isTestingT(info.TypeOf(params[0].Type))
}

func isTestingT(t types.Type) bool {
	ptr, ok := t.(*types.Pointer)
	if !ok {
		return false
	}

	named, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok {
		return false
	}

	obj := named.Obj()

	return obj.Pkg() != nil && obj.Pkg().Path() == testingPath && obj.Name() == testingT
}
