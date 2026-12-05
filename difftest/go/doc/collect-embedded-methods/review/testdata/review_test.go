package doc

import (
	"go/ast"
	"testing"
)

func TestGoLeanCollectEmbeddedMethodsReview(t *testing.T) {
	root, middle, leaf, sentinel := &namedType{}, &namedType{}, &namedType{}, &namedType{}
	root.embedded = embeddedSet{middle: true}
	middle.embedded = embeddedSet{leaf: false}
	leaf.embedded = embeddedSet{root: false}
	f := &Func{Name: "M", Recv: "*Leaf", Orig: "*Leaf", Decl: &ast.FuncDecl{
		Recv: &ast.FieldList{List: []*ast.Field{{Type: &ast.StarExpr{X: ast.NewIdent("Leaf")}}}},
	}}
	leaf.methods = methodSet{"M": f, "Skipped": &Func{Name: "Skipped", Level: 1}}
	visited := embeddedSet{sentinel: true}
	got := make(methodSet)
	new(reader).collectEmbeddedMethods(got, root, "Root", false, 1, visited)
	promoted := got["M"]
	if len(got) != 1 || promoted == nil || promoted == f || promoted.Decl == f.Decl ||
		promoted.Recv != "Root" || promoted.Orig != "*Leaf" || promoted.Level != 2 || f.Recv != "*Leaf" {
		t.Fatalf("unexpected promoted method: %+v", promoted)
	}
	if len(visited) != 1 || !visited[sentinel] {
		t.Fatalf("visited state was not restored: %v", visited)
	}
}
