package teststyle

import (
	"go/ast"

	"github.com/mocoarow/teststyle/internal/shape"
	"github.com/mocoarow/teststyle/internal/testfunc"
)

func (c fileContext) checkDupCase() {
	first := map[string]*ast.FuncDecl{}

	for _, decl := range c.file.Decls {
		d, ok := decl.(*ast.FuncDecl)
		if !ok || !testfunc.IsTest(d, c.pass.TypesInfo) {
			continue
		}

		s := shape.Of(d.Body)
		if f, ok := first[s]; ok {
			c.pass.Reportf(d.Name.Pos(), "test %s has the same shape as %s", d.Name.Name, f.Name.Name)

			continue
		}

		first[s] = d
	}
}
