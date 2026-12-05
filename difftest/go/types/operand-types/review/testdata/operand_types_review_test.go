package types

import (
	"go/token"
	"runtime"
	"slices"
	"testing"
)

func TestGoLeanReviewOperandTypes(t *testing.T) {
	if operandTypes(nil) != nil || operandTypes(make([]*operand, 0, 3)) != nil {
		t.Fatal("empty input returned a nonnil slice")
	}
	first, second := NewPointer(Typ[Int]), NewPointer(Typ[Int])
	named := NewNamed(NewTypeName(token.NoPos, nil, "Number", nil), Typ[Int], nil)
	alias := NewAlias(NewTypeName(token.NoPos, nil, "OtherNumber", nil), named)
	var typedNil *Basic
	input := []*operand{
		{mode_: invalid, typ_: second},
		{mode_: variable, typ_: nil},
		{mode_: value, typ_: typedNil},
		{mode_: typexpr, typ_: first},
		{mode_: constant_, typ_: alias},
		{mode_: variable, typ_: second},
	}
	want := []Type{second, nil, typedNil, first, alias, second}
	got := operandTypes(input)
	if !slices.Equal(got, want) || got[2] == nil {
		t.Fatal("operandTypes changed order or type identity")
	}
	if !Identical(first, second) || Type(first) == Type(second) || !Identical(named, alias) || Type(named) == Type(alias) {
		t.Fatal("type fixtures do not distinguish equality from pointer identity")
	}
	got[0] = nil
	if input[0].typ_ != second {
		t.Fatal("changing the returned slice changed the first operand")
	}
	bad := []*operand{input[0], input[1], nil, input[2]}
	defer func() {
		if _, ok := recover().(runtime.Error); !ok {
			t.Fatal("nil pointer after present operands did not cause a runtime panic")
		}
	}()
	operandTypes(bad)
}
