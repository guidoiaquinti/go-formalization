package doc

import (
	"go/ast"
	"go/token"
	"testing"
)

func TestGoLeanFilterSpecListReview(t *testing.T) {
	check := func(call func(*reader, []ast.Spec, token.Token) []ast.Spec) bool {
		originalType := &ast.Ident{Name: "int", NamePos: 7}
		private := &ast.ValueSpec{Names: []*ast.Ident{{Name: "hidden", NamePos: 2}}, Type: originalType}
		first := &ast.ValueSpec{Names: []*ast.Ident{{Name: "First", NamePos: 10}}}
		second := &ast.ValueSpec{Names: []*ast.Ident{{Name: "Second", NamePos: 20}}}
		list := make([]ast.Spec, 3, 5)
		list[0], list[1], list[2] = private, first, second
		got := call(new(reader), list, token.CONST)
		copied, ok := first.Type.(*ast.Ident)
		return ok && copied != originalType && copied.Name == "int" && copied.Pos() == first.Pos() &&
			second.Type == nil && len(got) == 2 && cap(got) == 5 && &got[0] == &list[0] &&
			got[0] == first && got[1] == second
	}
	if !check((*reader).filterSpecList) {
		t.Fatal("filterSpecList lost implicit constant type, reset, or survivor order")
	}
	if check(func(r *reader, specs []ast.Spec, _ token.Token) []ast.Spec {
		return r.filterSpecList(specs, token.VAR)
	}) {
		t.Fatal("control accepted skipping constant type preprocessing")
	}
}
