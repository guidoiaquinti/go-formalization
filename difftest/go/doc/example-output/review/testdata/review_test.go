package doc

import (
	"go/ast"
	"go/token"
	"strings"
	"testing"
)

func TestGoLeanExampleOutputReview(t *testing.T) {
	block := &ast.BlockStmt{Lbrace: 10, Rbrace: 110}
	comment := func(position token.Pos, text string) *ast.CommentGroup {
		return &ast.CommentGroup{List: []*ast.Comment{{Slash: position, Text: text}}}
	}
	first := comment(15, "// Output: earlier")
	last := comment(40, "// uNoRdErEd OuTpUt:  \tkept")
	outside := comment(112, "// Output: outside")
	laterInSlice := comment(70, "// Output: after break")
	groups := []*ast.CommentGroup{first, last, outside, laterInSlice}
	want := "\tkept\n"
	if got, unordered, ok := exampleOutput(block, groups); got != want || !unordered || !ok {
		t.Fatalf("exampleOutput = (%q, %t, %t), want (%q, true, true)", got, unordered, ok, want)
	}
	if got, _, _ := exampleOutput(block, []*ast.CommentGroup{first}); got == want {
		t.Fatal("control failed to distinguish selecting the first group")
	}
	if got, _, _ := exampleOutput(block, []*ast.CommentGroup{first, last, laterInSlice}); got == want {
		t.Fatal("control failed to distinguish scanning past the out-of-range group")
	}
	if strings.TrimSpace(want) == want {
		t.Fatal("control failed to distinguish trimming the output suffix")
	}
	if got, unordered, ok := exampleOutput(block, []*ast.CommentGroup{first, comment(40, "// ordinary comment")}); got != "" || unordered || ok {
		t.Fatalf("non-marker last group returned (%q, %t, %t)", got, unordered, ok)
	}
}
