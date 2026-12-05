package types

import (
	"go/ast"
	"go/token"
	"testing"
)

func TestGoLeanReviewQualifiedOperandString(t *testing.T) {
	owner := NewPackage("example.test/p", "p")
	named := NewNamed(NewTypeName(token.NoPos, owner, "Key", nil), Typ[Int], nil)
	bound := NewNamed(NewTypeName(token.NoPos, owner, "Limit", nil), NewInterfaceType(nil, nil).Complete(), nil)
	param := NewTypeParam(NewTypeName(token.NoPos, nil, "T", nil), bound)
	callCount := 0
	qualify := func(pkg *Package) string {
		if pkg != owner {
			t.Fatalf("unexpected qualifier package: %v", pkg)
		}
		callCount++
		return "visible"
	}
	for i, fixture := range []struct {
		operand operand
		want    string
		calls   int
	}{
		{operand{mode_: value, typ_: named, expr: ast.NewIdent("x")}, "x (value of int type visible.Key)", 1},
		{operand{mode_: typexpr, typ_: named}, "visible.Key (type)", 1},
		{operand{mode_: typexpr, typ_: named, expr: ast.NewIdent("x")}, "x (type)", 0},
		{operand{mode_: value, typ_: param}, "value of type T constrained by visible.Limit", 1},
	} {
		callCount = 0
		if got := operandString(&fixture.operand, qualify); got != fixture.want || callCount != fixture.calls {
			t.Fatalf("control %d: got %q with %d calls, want %q with %d calls", i+1, got, callCount, fixture.want, fixture.calls)
		}
	}
}
