package types

import (
	"go/constant"
	"testing"
)

func TestGoLeanTypeAndValueMetadata(t *testing.T) {
	copiedNil := *Typ[UntypedNil]
	var typedNil *Basic
	typeCases := []Type{nil, typedNil, &copiedNil, Typ[UntypedNil], Typ[Int]}
	valueCases := []constant.Value{nil, constant.MakeInt64(47)}
	classes := map[operandMode]int{
		novalue: 0x01, typexpr: 0x02, builtin: 0x04, constant_: 0x08,
		variable: 0x68, mapindex: 0xc8, value: 0x08, commaok: 0x88, commaerr: 0x08,
	}
	predicates := []func(TypeAndValue) bool{
		TypeAndValue.IsVoid, TypeAndValue.IsType, TypeAndValue.IsBuiltin, TypeAndValue.IsValue,
		TypeAndValue.IsNil, TypeAndValue.Addressable, TypeAndValue.Assignable, TypeAndValue.HasOk,
	}
	for n := range 256 {
		mode := operandMode(n)
		for i, typ := range typeCases {
			want := classes[mode]
			if mode == value && i == 3 {
				want |= 0x10
			}
			for _, constantValue := range valueCases {
				x := TypeAndValue{mode, typ, constantValue}
				got := 0
				for bit, predicate := range predicates {
					if predicate(x) {
						got |= 1 << bit
					}
				}
				if got != want {
					t.Fatalf("mode %d type case %d constant %v: got %08b, want %08b", mode, i, constantValue, got, want)
				}
			}
		}
	}
}
