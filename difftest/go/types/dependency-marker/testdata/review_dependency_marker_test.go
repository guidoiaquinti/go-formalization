package types

import (
	"go/constant"
	"go/token"
	"testing"
)

func checkRepeatedDependencyMarker[T comparable](t *testing.T, object *T, marker func(*T)) {
	t.Helper()
	before := *object
	for range 3 {
		marker(object)
		if *object != before {
			t.Fatalf("dependency marker changed a %T", object)
		}
	}
	marker(nil)
}

func TestGoLeanReviewDependencyMarker(t *testing.T) {
	pkg := NewPackage("example.test/review", "review")
	named := NewNamed(NewTypeName(token.Pos(97), pkg, "Named", nil), Typ[Int], nil)
	receiver := NewVar(token.Pos(113), pkg, "recv", NewPointer(named))
	signature := NewSignatureType(receiver, nil, nil, NewTuple(NewParam(127, pkg, "xs", NewSlice(Typ[String]))), NewTuple(NewVar(137, pkg, "out", Typ[Bool])), true)
	checkRepeatedDependencyMarker(t, NewConst(139, pkg, "Odd", Typ[UntypedString], constant.MakeString("α\x00")), (*Const).isDependency)
	checkRepeatedDependencyMarker(t, NewFunc(149, pkg, "Compute", signature), (*Func).isDependency)
	checkRepeatedDependencyMarker(t, NewField(151, pkg, "Named", named, true), (*Var).isDependency)
}
