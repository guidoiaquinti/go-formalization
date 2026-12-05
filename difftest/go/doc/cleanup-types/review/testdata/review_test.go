package doc

import (
	"go/ast"
	"slices"
	"testing"
)

func TestGoLeanCleanupTypesReview(t *testing.T) {
	check := func(call func(*reader)) bool {
		old, rescued := &Value{Doc: "old"}, &Value{Doc: "rescued"}
		factory, method, ignored := &Func{Name: "Factory"}, &Func{Name: "Method"}, &Func{Name: "Ignored"}
		r := &reader{
			types: map[string]*namedType{
				"Missing": {name: "Missing", isEmbedded: true, values: []*Value{rescued},
					funcs: methodSet{"Factory": factory}, methods: methodSet{"KeptNil": ignored, "Method": method}},
				"int":     {name: "int", methods: methodSet{"Ignored": ignored}},
				"Visible": {name: "Visible", decl: &ast.GenDecl{}},
				"hidden":  {name: "hidden", decl: &ast.GenDecl{}},
			},
			funcs:  methodSet{"Factory": ignored, "KeptNil": nil},
			values: []*Value{old},
		}
		call(r)
		nilBinding, present := r.funcs["KeptNil"]
		_, hasPredeclaredMethod := r.funcs["Ignored"]
		return len(r.types) == 1 && r.types["Visible"] != nil &&
			slices.Equal(r.values, []*Value{old, rescued}) &&
			r.funcs["Factory"] == factory && r.funcs["Method"] == method &&
			present && nilBinding == nil && !hasPredeclaredMethod
	}
	if !check((*reader).cleanupTypes) {
		t.Fatal("cleanupTypes violated deletion, rescue, or binding precedence")
	}
	if check(func(r *reader) {
		// Treating a nil map value as absent lets the rescued method occupy this slot.
		delete(r.funcs, "KeptNil")
		r.cleanupTypes()
	}) {
		t.Fatal("control did not reject treating present nil as absent")
	}
}
