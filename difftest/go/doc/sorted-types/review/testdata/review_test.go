package doc

import (
	"go/ast"
	"go/token"
	"slices"
	"testing"
)

func TestGoLeanSortedTypesReview(t *testing.T) {
	decl := &ast.GenDecl{}
	embedded := &Func{Name: "Embed", Orig: "*É", Level: 1, Decl: &ast.FuncDecl{}}
	c := &Value{Decl: &ast.GenDecl{Tok: token.CONST}}
	v := &Value{Decl: &ast.GenDecl{Tok: token.VAR}}
	input := map[string]*namedType{
		"inverse-z": {name: "A\xff", doc: "text\x00", decl: decl, values: []*Value{v, c},
			funcs: methodSet{"Embed": embedded}, methods: methodSet{"Embed": embedded}},
		"inverse-a": {name: "é"},
	}
	for _, all := range []bool{false, true} {
		got := sortedTypes(input, all)
		if len(got) != 2 || got[0].Name != "A\xff" || got[1].Name != "é" ||
			got[0].Doc != "text\x00" || got[0].Decl != decl ||
			!slices.Equal(got[0].Consts, []*Value{c}) || !slices.Equal(got[0].Vars, []*Value{v}) ||
			!slices.Equal(got[0].Funcs, []*Func{embedded}) {
			t.Fatalf("allMethods=%t: incorrect identity, metadata, or order: %+v", all, got)
		}
		if all && !slices.Equal(got[0].Methods, []*Func{embedded}) || !all && len(got[0].Methods) != 0 {
			t.Fatalf("allMethods=%t: methods = %v", all, got[0].Methods)
		}
		if sortedTypes(input, all)[0] == got[0] {
			t.Fatal("returned Type pointer was reused")
		}
	}
	if got := sortedTypes(nil, false); got == nil || len(got) != 0 {
		t.Fatalf("nil input returned %#v", got)
	}
}
