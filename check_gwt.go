package teststyle

import (
	"go/ast"
	"strings"

	"github.com/mocoarow/teststyle/internal/gwt"
)

func (c fileContext) checkGWT(d *ast.FuncDecl) {
	var words []string

	for _, g := range c.file.Comments {
		if g.Pos() > d.End() {
			break
		}

		if g.Pos() < d.Pos() {
			continue
		}

		for _, cm := range g.List {
			words = append(words, gwt.Words(commentText(cm.Text), c.patterns.gwt)...)
		}
	}

	if !gwt.InOrder(words) {
		c.pass.Reportf(d.Name.Pos(), "test %s lacks given, when and then comments in order", d.Name.Name)
	}
}

func commentText(raw string) string {
	if text, ok := strings.CutPrefix(raw, "//"); ok {
		return strings.TrimSpace(text)
	}

	return strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(raw, "/*"), "*/"))
}
