package table_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/teststyle/internal/table"
)

type parsed struct {
	body *ast.BlockStmt
	loop *ast.RangeStmt
	info *types.Info
}

func parse(t *testing.T, body string) parsed {
	t.Helper()

	src := "package a\nimport \"testing\"\nvar pkgTests = []int{1}\nfunc f() []int { return nil }\n" +
		"type runner struct{}\nfunc (runner) Run(string, func(*testing.T)) bool { return true }\n" +
		"func TestX(t *testing.T) {\n" + body + "\n}"
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "a_test.go", src, 0)
	require.NoError(t, err)

	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	_, err = conf.Check("a", fset, []*ast.File{f}, info)
	require.NoError(t, err)

	d, ok := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
	require.True(t, ok)

	var loop *ast.RangeStmt
	ast.Inspect(d.Body, func(n ast.Node) bool {
		if r, ok := n.(*ast.RangeStmt); ok && loop == nil {
			loop = r
		}

		return true
	})
	require.NotNil(t, loop)

	return parsed{body: d.Body, loop: loop, info: info}
}

func Test_IsLoop_shouldReturnTrue_whenBodyCallsTestingTRun(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "direct", body: "for _, tt := range []int{1} { t.Run(\"\", func(t *testing.T) { _ = tt }) }"},
		{name: "nested", body: "for _, tt := range []int{1} { if true { t.Run(\"\", func(t *testing.T) { _ = tt }) } }"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			p := parse(t, tt.body)

			// when
			got := table.IsLoop(p.loop, p.info)

			// then
			assert.True(t, got)
		})
	}
}

func Test_IsLoop_shouldReturnFalse_whenBodyDoesNotCallTestingTRun(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "no call", body: "for _, tt := range []int{1} { _ = tt }"},
		{name: "other Run", body: "for _, tt := range []int{1} { runner{}.Run(\"\", func(t *testing.T) { _ = tt }) }"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			p := parse(t, tt.body)

			// when
			got := table.IsLoop(p.loop, p.info)

			// then
			assert.False(t, got)
		})
	}
}

func Test_Literal_shouldReturnLiteral_whenRangeIsOverLiteralOrLocalVar(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "literal", body: "for range []int{1} {}"},
		{name: "short var", body: "tests := []int{1}\nfor range tests {}"},
		{name: "var decl", body: "var tests = []int{1}\nfor range tests {}"},
		{name: "map", body: "tests := map[string]int{\"a\": 1}\nfor range tests {}"},
		{name: "multi assign", body: "n, tests := 1, []int{1}\n_ = n\nfor range tests {}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			p := parse(t, tt.body)

			// when
			lit, ok := table.Literal(p.loop, p.body, p.info)

			// then
			require.True(t, ok)
			assert.NotNil(t, lit)
		})
	}
}

func Test_Literal_shouldReturnFalse_whenRangeIsNotOverLocalLiteral(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "package var", body: "for range pkgTests {}"},
		{name: "call", body: "for range f() {}"},
		{name: "var from call", body: "tests := f()\nfor range tests {}"},
		{name: "integer", body: "for range 3 {}"},
		{name: "shadowed by call", body: "tests := []int{1}\n_ = tests\n{\ntests := f()\nfor range tests {}\n}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			p := parse(t, tt.body)

			// when
			_, ok := table.Literal(p.loop, p.body, p.info)

			// then
			assert.False(t, ok)
		})
	}
}
