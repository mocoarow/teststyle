package teststyle

import (
	"go/ast"

	"github.com/mocoarow/teststyle/internal/table"
)

func (c fileContext) checkNoBranch(d *ast.FuncDecl) {
	subtests := c.subtestBodies(d.Body)
	elseIfs := map[*ast.IfStmt]bool{}

	ast.Inspect(d.Body, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.FuncLit:
			return subtests[s]
		case *ast.IfStmt:
			if elseIf, ok := s.Else.(*ast.IfStmt); ok {
				elseIfs[elseIf] = true
			}

			if !elseIfs[s] {
				c.reportBranch(s, "if")
			}
		case *ast.ForStmt:
			c.reportBranch(s, "for")
		case *ast.RangeStmt:
			if !table.IsLoop(s, c.pass.TypesInfo) {
				c.reportBranch(s, "for")
			}
		case *ast.SwitchStmt, *ast.TypeSwitchStmt:
			c.reportBranch(s, "switch")
		case *ast.SelectStmt:
			c.reportBranch(s, "select")
		}

		return true
	})
}

func (c fileContext) subtestBodies(body *ast.BlockStmt) map[*ast.FuncLit]bool {
	bodies := map[*ast.FuncLit]bool{}

	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || !table.IsRun(call, c.pass.TypesInfo) {
			return true
		}

		for _, arg := range call.Args {
			if lit, ok := arg.(*ast.FuncLit); ok {
				bodies[lit] = true
			}
		}

		return true
	})

	return bodies
}

func (c fileContext) reportBranch(n ast.Node, keyword string) {
	c.pass.Reportf(n.Pos(), "test has %s statement", keyword)
}
