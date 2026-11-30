package constant

import (
	"math/big"
	"testing"
)

func TestGoLeanValueMarkerInterfaceControl(t *testing.T) {
	left, right := &stringVal{s: "\xff"}, &stringVal{s: "\x00"}
	tree := &stringVal{l: left, r: right}
	integer, rational := big.NewInt(-77), big.NewRat(-7, 3)
	floating := new(big.Float).SetPrec(96).SetInf(true)
	real, imaginary := int64Val(-17), int64Val(29)
	var typedNil *stringVal
	values := []Value{unknownVal{}, boolVal(true), typedNil, tree, int64Val(-19),
		intVal{integer}, ratVal{rational}, floatVal{floating}, complexVal{real, imaginary}}
	for _, value := range values {
		value.implementsValue()
	}
	if tree.l != left || tree.r != right || tree.s != "" ||
		left.s != "\xff" || right.s != "\x00" {
		t.Fatal("marker modified a lazy string tree")
	}
	if integer.String() != "-77" || rational.RatString() != "-7/3" ||
		!floating.IsInf() || !floating.Signbit() || floating.Prec() != 96 {
		t.Fatal("marker modified an initialized numeric payload")
	}
}
