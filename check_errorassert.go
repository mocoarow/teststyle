package teststyle

import (
	"go/ast"
	"go/types"
)

const assertPkg = "github.com/stretchr/testify/assert"

func isErrorAssert(fn *types.Func) bool {
	if fn.Pkg() == nil || fn.Pkg().Path() != assertPkg {
		return false
	}

	if fn.Name() != "Error" && fn.Name() != "Errorf" {
		return false
	}

	recv := fn.Signature().Recv()

	return recv == nil || isAssertions(recv.Type())
}

func isAssertions(t types.Type) bool {
	ptr, ok := t.(*types.Pointer)
	if !ok {
		return false
	}

	named, ok := ptr.Elem().(*types.Named)

	return ok && named.Obj().Name() == "Assertions"
}

func (c fileContext) checkErrorAssert() {
	ast.Inspect(c.file, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}

		fn, ok := c.pass.TypesInfo.Uses[id].(*types.Func)
		if ok && isErrorAssert(fn) {
			c.pass.Reportf(id.Pos(), "use assert.ErrorIs instead of assert.%s", fn.Name())
		}

		return true
	})
}
