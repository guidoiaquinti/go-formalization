package types

import (
	"go/token"
	"testing"
)

func TestGoLeanCompositeKindReview(t *testing.T) {
	pkg := NewPackage("probe/composite-review", "probe")
	name := func(s string) *TypeName { return NewTypeName(token.NoPos, pkg, s, nil) }
	integer := Typ[Int]
	union := NewUnion([]*Term{NewTerm(true, integer), NewTerm(true, Typ[String])})
	constraint := NewInterfaceType(nil, []Type{union}).Complete()
	for _, w := range []struct {
		typ  Type
		want string
	}{
		{Typ[UntypedNil], ""},
		{NewArray(integer, 0), "array"},
		{NewSlice(integer), "slice"},
		{NewStruct(nil, nil), "struct"},
		{NewPointer(integer), "pointer"},
		{NewSignatureType(nil, nil, nil, nil, nil, false), "func"},
		{constraint, "interface"},
		{NewMap(Typ[String], integer), "map"},
		{NewChan(RecvOnly, integer), "chan"},
		{NewTuple(NewVar(token.NoPos, pkg, "x", integer)), "tuple"},
		{union, "union"},
		{NewAlias(name("Alias"), NewNamed(name("Slice"), NewSlice(integer), nil)), "slice"},
		{NewTypeParam(name("Bound"), constraint), "interface"},
	} {
		if got := compositeKind(w.typ); got != w.want {
			t.Errorf("compositeKind(%T %v) = %q, want %q", w.typ, w.typ, got, w.want)
		}
	}
}
