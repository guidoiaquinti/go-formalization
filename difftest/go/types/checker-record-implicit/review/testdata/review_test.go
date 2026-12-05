package types

import (
	"go/ast"
	"go/token"
	"testing"
)

func TestGoLeanReviewRecordImplicit(t *testing.T) {
	fset := token.NewFileSet()
	pkg := NewPackage("example.org/implicit", "implicit")
	first, second := ast.NewIdent("same"), ast.NewIdent("same")
	old := NewVar(1, pkg, "old", Typ[Int])
	other := NewVar(1, pkg, "other", Typ[Int])
	info := &Info{Implicits: map[ast.Node]Object{first: old, second: other}}
	check := NewChecker(&Config{}, fset, pkg, info)
	var typedNil *Var
	check.recordImplicit(first, typedNil)
	result, has := info.Implicits[first]
	if !has || result == nil || result != typedNil || info.Implicits[second] != other || len(info.Implicits) != 2 {
		t.Fatal("typed nil did not replace exactly the original node identity")
	}

	expectPanic := func(call func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Fatal("nil interface did not panic")
			}
		}()
		call()
	}
	expectPanic(func() { check.recordImplicit(second, nil) })
	if info.Implicits[second] != other || len(info.Implicits) != 2 {
		t.Fatal("failed recording modified the map")
	}
	disabled := &Info{}
	check = NewChecker(&Config{}, fset, pkg, disabled)
	check.recordImplicit(first, old)
	expectPanic(func() { check.recordImplicit(nil, old) })
	if disabled.Implicits != nil {
		t.Fatal("disabled recording initialized the map")
	}
}
