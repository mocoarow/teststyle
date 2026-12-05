package shape_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/teststyle/internal/shape"
)

func body(t *testing.T, src string) *ast.BlockStmt {
	t.Helper()

	f, err := parser.ParseFile(token.NewFileSet(), "a.go", "package p\nfunc f() {\n"+src+"\n}", parser.ParseComments)
	require.NoError(t, err)

	d, ok := f.Decls[0].(*ast.FuncDecl)
	require.True(t, ok)

	return d.Body
}

func Test_Of_shouldReturnSameShape_whenOnlyLiteralsDiffer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		a    string
		b    string
	}{
		{name: "int", a: "x := f(1)\n_ = x", b: "x := f(2)\n_ = x"},
		{name: "string", a: `assert.Equal(t, "a", g("b"))`, b: `assert.Equal(t, "c", g("d"))`},
		{name: "float", a: "_ = f(1.5)", b: "_ = f(2.5)"},
		{name: "rune", a: "_ = f('a')", b: "_ = f('b')"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			a, b := body(t, tt.a), body(t, tt.b)

			// when
			got := shape.Of(a) == shape.Of(b)

			// then
			assert.True(t, got)
		})
	}
}

func Test_Of_shouldReturnSameShape_whenOnlyCommentsDiffer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		a    string
		b    string
	}{
		{name: "field", a: "tests := []struct {\nx int // note\n}{}\n_ = tests", b: "tests := []struct {\nx int\n}{}\n_ = tests"},
		{name: "var", a: "var (\n// note\nx = 1\n)\n_ = x", b: "var (\nx = 1\n)\n_ = x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			a, b := body(t, tt.a), body(t, tt.b)

			// when
			got := shape.Of(a) == shape.Of(b)

			// then
			assert.True(t, got)
		})
	}
}

func Test_Of_shouldReturnDifferentShape_whenIdentifierDiffers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		a    string
		b    string
	}{
		{name: "variable", a: "x := f(1)\n_ = x", b: "y := f(1)\n_ = y"},
		{name: "selector", a: "assert.Equal(t, 1, f())", b: "assert.NotEqual(t, 1, f())"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			a, b := body(t, tt.a), body(t, tt.b)

			// when
			got := shape.Of(a) == shape.Of(b)

			// then
			assert.False(t, got)
		})
	}
}

func Test_Of_shouldReturnDifferentShape_whenOperatorDiffers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		a    string
		b    string
	}{
		{name: "binary", a: "_ = 1 + 2", b: "_ = 1 - 2"},
		{name: "assign", a: "x := 1", b: "x = 1"},
		{name: "unary", a: "_ = -x", b: "_ = !x"},
		{name: "incdec", a: "x++", b: "x--"},
		{name: "branch", a: "for {\nbreak\n}", b: "for {\ncontinue\n}"},
		{name: "range", a: "for k := range m {\n_ = k\n}", b: "for k = range m {\n_ = k\n}"},
		{name: "decl", a: "var x = 1\n_ = x", b: "const x = 1\n_ = x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			a, b := body(t, tt.a), body(t, tt.b)

			// when
			got := shape.Of(a) == shape.Of(b)

			// then
			assert.False(t, got)
		})
	}
}

func Test_Of_shouldReturnDifferentShape_whenFormDiffers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		a    string
		b    string
	}{
		{name: "chan direction", a: "var c chan<- int\n_ = c", b: "var c <-chan int\n_ = c"},
		{name: "ellipsis", a: "f(xs...)", b: "f(xs)"},
		{name: "slice bound", a: "_ = s[i:]", b: "_ = s[:i]"},
		{name: "literal kind", a: "_ = f(1)", b: `_ = f("a")`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			a, b := body(t, tt.a), body(t, tt.b)

			// when
			got := shape.Of(a) == shape.Of(b)

			// then
			assert.False(t, got)
		})
	}
}

func Test_Of_shouldReturnDifferentShape_whenNestingDiffers(t *testing.T) {
	t.Parallel()

	// given
	a, b := body(t, "f(g(), h())"), body(t, "f(g(h()))")

	// when
	got := shape.Of(a) == shape.Of(b)

	// then
	assert.False(t, got)
}
