package doc

import (
	"go/ast"
	"go/token"
	"testing"
)

func TestGoLeanASTScanReview(t *testing.T) {
	t.Run("lastComment", func(t *testing.T) {
		group := func(pos token.Pos) *ast.CommentGroup {
			return &ast.CommentGroup{List: []*ast.Comment{{Slash: pos, Text: "//"}}}
		}
		block := &ast.BlockStmt{Lbrace: 10, Rbrace: 25}
		before, first, atEnd, outside, later := group(3), group(10), group(24), group(25), group(16)
		i, got := lastComment(block, []*ast.CommentGroup{before, first, atEnd, outside, later})
		if i != 2 || got != atEnd {
			t.Fatalf("lastComment returned (%d, %p), want (2, %p)", i, got, atEnd)
		}
		if i, got := lastComment(nil, []*ast.CommentGroup{nil}); i != 0 || got != nil {
			t.Fatalf("lastComment for nil block = (%d, %p)", i, got)
		}
	})
	t.Run("hasExportedName", func(t *testing.T) {
		if !hasExportedName([]*ast.Ident{ast.NewIdent("Éclair"), nil}) {
			t.Fatal("Unicode uppercase name did not terminate the scan")
		}
		for _, name := range []string{"_A", "a", "", "\xffA", "ǅ"} {
			if hasExportedName([]*ast.Ident{ast.NewIdent(name)}) {
				t.Errorf("hasExportedName accepted %q", name)
			}
		}
		defer func() {
			if recover() == nil {
				t.Error("reached nil identifier did not panic")
			}
		}()
		hasExportedName([]*ast.Ident{ast.NewIdent("a"), nil, ast.NewIdent("A")})
	})
}
