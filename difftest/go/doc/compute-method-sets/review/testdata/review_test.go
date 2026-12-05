package doc

import (
	"go/ast"
	"testing"
)

func TestGoLeanComputeMethodSetsReview(t *testing.T) {
	check := func(call func(*reader)) bool {
		original := &Func{Name: "M", Recv: "Leaf", Orig: "Leaf",
			Decl: &ast.FuncDecl{Name: ast.NewIdent("M"), Recv: &ast.FieldList{
				List: []*ast.Field{{Type: ast.NewIdent("Leaf")}},
			}},
		}
		leaf := &namedType{name: "Leaf", methods: methodSet{"M": original}}
		root := &namedType{name: "Root", isStruct: true, methods: make(methodSet),
			embedded: embeddedSet{leaf: false}}
		nonstruct := &namedType{name: "Other", methods: make(methodSet),
			embedded: embeddedSet{leaf: false}}
		keep := &ast.Field{Type: ast.NewIdent("keep")}
		before := &ast.InterfaceType{Methods: &ast.FieldList{
			List: []*ast.Field{{Type: ast.NewIdent("int")}, keep},
		}}
		after := &ast.InterfaceType{Methods: &ast.FieldList{
			List: []*ast.Field{{Type: ast.NewIdent("int")}},
		}}
		r := &reader{
			types:           map[string]*namedType{"Root": root, "Other": nonstruct, "Leaf": leaf},
			shadowedPredecl: map[string]bool{"int": false},
			fixmap:          map[string][]*ast.InterfaceType{"int": {before, nil, after}},
		}
		failed := func() (panicked bool) {
			defer func() { panicked = recover() != nil }()
			call(r)
			return false
		}()
		promoted := root.methods["M"]
		return failed && promoted != nil && promoted != original && promoted.Recv == "Root" &&
			promoted.Orig == "Leaf" && promoted.Level == 1 && len(nonstruct.methods) == 0 &&
			before.Incomplete && len(before.Methods.List) == 1 && before.Methods.List[0] == keep &&
			!after.Incomplete && len(after.Methods.List) == 1
	}
	if !check((*reader).computeMethodSets) {
		t.Fatal("method promotion and earlier interface fixup must survive the later fixup panic")
	}
	if check(func(r *reader) {
		for name := range r.shadowedPredecl {
			for _, target := range r.fixmap[name] {
				removeAnonymousField(name, target)
			}
		}
		r.computeMethodSets()
	}) {
		t.Fatal("control did not reject applying interface fixups before method promotion")
	}
}
