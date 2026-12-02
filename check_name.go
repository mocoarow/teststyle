package teststyle

import "go/ast"

func (c fileContext) checkName(d *ast.FuncDecl) {
	if !c.patterns.name.MatchString(d.Name.Name) {
		c.pass.Reportf(d.Name.Pos(), "test name %q does not match %q", d.Name.Name, c.patterns.name.String())
	}
}
