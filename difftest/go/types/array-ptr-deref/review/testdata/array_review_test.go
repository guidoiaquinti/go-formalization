package types

import (
	"go/token"
	"testing"
)

func TestGoLeanArrayPtrDerefReview(t *testing.T) {
	pkg := NewPackage("probe/arrreview", "arrreview")
	name := func(s string) *TypeName { return NewTypeName(token.NoPos, pkg, s, nil) }
	array := NewArray(Typ[Int16], 4)
	namedArray := NewNamed(name("Array"), array, nil)
	aliasArray := NewAlias(name("AliasArray"), namedArray)
	arrayPointer := NewPointer(aliasArray)
	pointerAlias := NewAlias(name("PointerAlias"), arrayPointer)
	namedPointer := NewNamed(name("NamedPointer"), arrayPointer, nil)
	namedPointerAlias := NewAlias(name("NamedPointerAlias"), namedPointer)
	slicePointerAlias := NewAlias(name("SlicePointerAlias"), NewPointer(NewSlice(Typ[Int16])))
	doublePointer := NewPointer(arrayPointer)
	for _, witness := range []struct {
		input Type
		want  Type
	}{
		{pointerAlias, array},
		{aliasArray, aliasArray},
		{namedPointerAlias, namedPointerAlias},
		{slicePointerAlias, slicePointerAlias},
		{doublePointer, doublePointer},
	} {
		if got := arrayPtrDeref(witness.input); got != witness.want {
			t.Errorf("arrayPtrDeref(%T %v) = %T %v, want exact identity %T %v",
				witness.input, witness.input, got, got, witness.want, witness.want)
		}
	}
}
