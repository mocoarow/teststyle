package testfunc_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/teststyle/internal/testfunc"
)

func funcDecl(t *testing.T, src string) (*ast.FuncDecl, *types.Info) {
	t.Helper()

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "a_test.go", "package a\nimport \"testing\"\n"+src, 0)
	require.NoError(t, err)

	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	_, err = conf.Check("a", fset, []*ast.File{f}, info)
	require.NoError(t, err)

	d, ok := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
	require.True(t, ok)

	return d, info
}

func Test_IsTest_shouldReturnTrue_whenFuncIsTest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		src  string
	}{
		{name: "underscore", src: "func Test_foo(t *testing.T) {}"},
		{name: "upper case", src: "func TestFoo(t *testing.T) {}"},
		{name: "prefix only", src: "func Test(t *testing.T) {}"},
		{name: "TestMain with testing.T", src: "func TestMain(t *testing.T) {}"},
		{name: "alias of testing.T", src: "type T = testing.T\nfunc TestX(t *T) {}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			d, info := funcDecl(t, tt.src)

			// when
			got := testfunc.IsTest(d, info)

			// then
			assert.True(t, got)
		})
	}
}

func Test_IsTest_shouldReturnFalse_whenParamIsNotTestingT(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		src  string
	}{
		{name: "testing.B", src: "func TestX(b *testing.B) {}"},
		{name: "testing.M", src: "func TestMain(m *testing.M) {}"},
		{name: "value testing.T", src: "func TestX(t testing.T) {}"},
		{name: "two params", src: "func TestX(t *testing.T, s string) {}"},
		{name: "no params", src: "var _ *testing.T\nfunc TestX() {}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			d, info := funcDecl(t, tt.src)

			// when
			got := testfunc.IsTest(d, info)

			// then
			assert.False(t, got)
		})
	}
}

func Test_IsTest_shouldReturnFalse_whenNameIsNotTest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		src  string
	}{
		{name: "lower case after prefix", src: "func Testfoo(t *testing.T) {}"},
		{name: "no prefix", src: "func helper(t *testing.T) {}"},
		{name: "method", src: "type s struct{}\nfunc (s) TestX(t *testing.T) {}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			d, info := funcDecl(t, tt.src)

			// when
			got := testfunc.IsTest(d, info)

			// then
			assert.False(t, got)
		})
	}
}
