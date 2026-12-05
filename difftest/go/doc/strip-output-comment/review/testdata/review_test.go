package doc

import (
	"go/ast"
	"go/token"
	"slices"
	"testing"
)

func TestGoLeanStripOutputReview(t *testing.T) {
	comment := func(position token.Pos, text string) *ast.CommentGroup {
		return &ast.CommentGroup{List: []*ast.Comment{{Slash: position, Text: text}}}
	}
	type strip func(*ast.BlockStmt, []*ast.CommentGroup) (*ast.BlockStmt, []*ast.CommentGroup)
	check := func(call strip) bool {
		before := comment(15, "// earlier")
		output := comment(40, "// Unordered output: ok")
		after := comment(150, "// outside")
		input := []*ast.CommentGroup{before, output, after}
		body := &ast.BlockStmt{Lbrace: 10, Rbrace: 110, List: []ast.Stmt{&ast.EmptyStmt{Semicolon: 14}}}
		got, surviving := call(body, input)
		return got != nil && got != body && got.Lbrace == 10 && got.Rbrace == 40 &&
			body.Rbrace == 110 && len(got.List) == 1 && &got.List[0] == &body.List[0] &&
			slices.Equal(surviving, []*ast.CommentGroup{before, after}) && cap(surviving) == 2 &&
			&surviving[0] != &input[0] && slices.Equal(input, []*ast.CommentGroup{before, output, after})
	}
	if !check(stripOutputComment) {
		t.Fatal("stripOutputComment lost brace, identity, or preservation guarantees")
	}
	if check(func(body *ast.BlockStmt, groups []*ast.CommentGroup) (*ast.BlockStmt, []*ast.CommentGroup) {
		copied := *body
		copied.Rbrace = groups[1].Pos()
		return &copied, append(groups[:1], groups[2:]...)
	}) {
		t.Fatal("control accepted in-place removal from the caller's slice")
	}
}
