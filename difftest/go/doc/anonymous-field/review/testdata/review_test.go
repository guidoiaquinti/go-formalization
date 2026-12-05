package doc

import (
	"go/ast"
	"testing"
)

func TestGoLeanRecordAnonymousFieldReview(t *testing.T) {
	r := &reader{types: map[string]*namedType{}}
	parent := &namedType{embedded: make(embeddedSet)}
	target := ast.NewIdent("T")
	star := &ast.StarExpr{X: target}
	if name := r.recordAnonymousField(parent, star); name != "T" {
		t.Fatalf("star name = %q", name)
	}
	child := r.types["T"]
	if child == nil || !child.isEmbedded || !parent.embedded[child] {
		t.Fatalf("direct star did not record pointer embedding: %+v", child)
	}
	if name := r.recordAnonymousField(parent, &ast.ParenExpr{X: star}); name != "T" {
		t.Fatalf("parenthesized name = %q", name)
	}
	if pointer, found := parent.embedded[child]; !found || pointer {
		t.Fatalf("parenthesized star changed outer type check: pointer=%t present=%t", pointer, found)
	}
	if name := r.recordAnonymousField(parent, &ast.SelectorExpr{X: ast.NewIdent("pkg"), Sel: ast.NewIdent("U")}); name != "U" || r.types["U"] != nil {
		t.Fatalf("imported type unexpectedly recorded: name=%q types=%v", name, r.types)
	}

	defer func() {
		if recover() == nil || !child.isEmbedded {
			t.Fatal("expected a nil parent-map panic after marking the child")
		}
	}()
	child.isEmbedded = false
	r.recordAnonymousField(&namedType{}, target)
}
