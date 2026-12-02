package table

import (
	"go/ast"
	"go/types"
)

const testingTRun = "(*testing.T).Run"

// IsLoop reports whether the body of r calls (*testing.T).Run.
func IsLoop(r *ast.RangeStmt, info *types.Info) bool {
	found := false

	ast.Inspect(r.Body, func(n ast.Node) bool {
		if found {
			return false
		}

		if call, ok := n.(*ast.CallExpr); ok && IsRun(call, info) {
			found = true
		}

		return true
	})

	return found
}

// IsRun reports whether call calls (*testing.T).Run.
func IsRun(call *ast.CallExpr, info *types.Info) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	fn, ok := info.Uses[sel.Sel].(*types.Func)

	return ok && fn.FullName() == testingTRun
}

// Literal returns the composite literal that r ranges over:
// the literal itself, or the literal assigned to a variable defined in body.
func Literal(r *ast.RangeStmt, body *ast.BlockStmt, info *types.Info) (*ast.CompositeLit, bool) {
	if lit, ok := r.X.(*ast.CompositeLit); ok {
		return lit, true
	}

	id, ok := r.X.(*ast.Ident)
	if !ok {
		return nil, false
	}

	obj := info.Uses[id]
	if obj == nil {
		return nil, false
	}

	var lit *ast.CompositeLit

	ast.Inspect(body, func(n ast.Node) bool {
		if lit != nil {
			return false
		}

		lit = definedLiteral(n, obj, info)

		return true
	})

	return lit, lit != nil
}

func definedLiteral(n ast.Node, obj types.Object, info *types.Info) *ast.CompositeLit {
	var names []*ast.Ident

	var values []ast.Expr

	switch s := n.(type) {
	case *ast.AssignStmt:
		names, values = identsOf(s.Lhs), s.Rhs
	case *ast.ValueSpec:
		names, values = s.Names, s.Values
	default:
		return nil
	}

	for i, name := range names {
		if i < len(values) && info.Defs[name] == obj {
			lit, _ := values[i].(*ast.CompositeLit)

			return lit
		}
	}

	return nil
}

func identsOf(exprs []ast.Expr) []*ast.Ident {
	ids := make([]*ast.Ident, len(exprs))
	for i, e := range exprs {
		ids[i], _ = e.(*ast.Ident)
	}

	return ids
}
