package doc

import (
	"go/ast"
	"go/token"
	"slices"
	"testing"
)

func TestGoLeanSortedValuesReview(t *testing.T) {
	value := func(tok token.Token, name string, order int) *Value {
		return &Value{Decl: &ast.GenDecl{Tok: tok, Specs: []ast.Spec{
			&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent(name)}},
		}}, order: order}
	}
	high := value(token.CONST, "A\x00\xff", 2)
	low := value(token.CONST, "A\x00\xff", -2)
	later := value(token.CONST, "é", -4)
	ignored := value(token.VAR, "", -9)
	input := []*Value{high, later, ignored, low}
	want := []*Value{low, high, later}
	got := sortedValues(input, token.CONST)
	if !slices.Equal(got, want) || cap(got) != len(input) {
		t.Fatalf("sorted values = %v with capacity %d, want %v", got, cap(got), want)
	}
	got[0] = nil
	if !slices.Equal(input, []*Value{high, later, ignored, low}) {
		t.Fatal("returned slice aliases input")
	}
	if empty := sortedValues(nil, token.CONST); empty == nil || len(empty) != 0 {
		t.Fatalf("nil input returned %#v", empty)
	}
}
