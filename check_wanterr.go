package teststyle

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/mocoarow/teststyle/internal/table"
)

func (c fileContext) checkWantErr(d *ast.FuncDecl) {
	ast.Inspect(d.Body, func(n ast.Node) bool {
		r, ok := n.(*ast.RangeStmt)
		if !ok || !table.IsLoop(r, c.pass.TypesInfo) {
			return true
		}

		if lit, ok := table.Literal(r, d.Body, c.pass.TypesInfo); ok {
			c.checkTableFields(lit)
		}

		return true
	})
}

func (c fileContext) checkTableFields(lit *ast.CompositeLit) {
	st, ok := rowStruct(c.pass.TypesInfo.TypeOf(lit))
	if !ok {
		return
	}

	rows := tableRows(lit)
	for i := range st.NumFields() {
		f := st.Field(i)
		if f.Pkg() != c.pass.Pkg || c.reportedFields[f] || !c.patterns.wantErr.MatchString(f.Name()) {
			continue
		}

		if isBool(f.Type()) || (isError(f.Type()) && c.mixesNil(rows, i, f.Name())) {
			c.reportedFields[f] = true
			c.pass.Reportf(f.Pos(), "table field %s mixes success and failure cases", f.Name())
		}
	}
}

func rowStruct(t types.Type) (*types.Struct, bool) {
	var elem types.Type

	switch u := t.Underlying().(type) {
	case *types.Slice:
		elem = u.Elem()
	case *types.Array:
		elem = u.Elem()
	case *types.Map:
		elem = u.Elem()
	default:
		return nil, false
	}

	if p, ok := elem.Underlying().(*types.Pointer); ok {
		elem = p.Elem()
	}

	st, ok := elem.Underlying().(*types.Struct)

	return st, ok
}

func tableRows(lit *ast.CompositeLit) []*ast.CompositeLit {
	rows := make([]*ast.CompositeLit, 0, len(lit.Elts))
	for _, e := range lit.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			e = kv.Value
		}

		if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
			e = u.X
		}

		if row, ok := e.(*ast.CompositeLit); ok {
			rows = append(rows, row)
		}
	}

	return rows
}

func (c fileContext) mixesNil(rows []*ast.CompositeLit, index int, name string) bool {
	hasNil, hasNonNil := false, false

	for _, row := range rows {
		if c.isNilField(row, index, name) {
			hasNil = true
		} else {
			hasNonNil = true
		}
	}

	return hasNil && hasNonNil
}

func (c fileContext) isNilField(row *ast.CompositeLit, index int, name string) bool {
	v := fieldValue(row, index, name)

	return v == nil || c.pass.TypesInfo.Types[v].IsNil()
}

func fieldValue(row *ast.CompositeLit, index int, name string) ast.Expr {
	for i, e := range row.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if !ok {
			if i == index {
				return e
			}

			continue
		}

		if key, ok := kv.Key.(*ast.Ident); ok && key.Name == name {
			return kv.Value
		}
	}

	return nil
}

func isBool(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)

	return ok && b.Kind() == types.Bool
}

func isError(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}
