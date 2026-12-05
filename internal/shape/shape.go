package shape

import (
	"fmt"
	"go/ast"
	"strings"
)

// Of returns the shape of body: node types, identifier names and operators in order.
// Basic literal values and comments are left out.
func Of(body *ast.BlockStmt) string {
	var b strings.Builder

	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			b.WriteString(")")

			return false
		}

		if _, ok := n.(*ast.CommentGroup); ok {
			return false
		}

		b.WriteString("(" + fmt.Sprintf("%T", n) + detail(n))

		return true
	})

	return b.String()
}

func detail(n ast.Node) string {
	switch x := n.(type) {
	case *ast.Ident:
		return " " + x.Name
	case *ast.BasicLit:
		return " " + x.Kind.String()
	case *ast.BinaryExpr:
		return " " + x.Op.String()
	case *ast.UnaryExpr:
		return " " + x.Op.String()
	case *ast.AssignStmt:
		return " " + x.Tok.String()
	case *ast.IncDecStmt:
		return " " + x.Tok.String()
	case *ast.BranchStmt:
		return " " + x.Tok.String()
	case *ast.RangeStmt:
		return " " + x.Tok.String()
	case *ast.GenDecl:
		return " " + x.Tok.String()
	default:
		return form(n)
	}
}

func form(n ast.Node) string {
	switch x := n.(type) {
	case *ast.ChanType:
		return fmt.Sprintf(" %d", x.Dir)
	case *ast.CallExpr:
		return fmt.Sprintf(" %t", x.Ellipsis.IsValid())
	case *ast.SliceExpr:
		return fmt.Sprintf(" %t %t", x.Low != nil, x.High != nil)
	default:
		return ""
	}
}
