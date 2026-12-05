package types

import (
	"go/ast"
	"go/constant"
	"testing"
)

func TestGoLeanReviewOperandType(t *testing.T) {
	left := NewPointer(Typ[String])
	right := NewPointer(Typ[String])
	if left == right || !Identical(left, right) {
		t.Fatal("expected distinct pointers for structurally identical types")
	}
	state := operand{mode_: invalid, typ_: left, expr: ast.NewIdent("witness"), val: constant.MakeInt64(17)}
	for _, stored := range []Type{left, right, (*Pointer)(nil), nil} {
		state.typ_ = stored
		for _, mode := range []operandMode{invalid, constant_, operandMode(255)} {
			state.mode_ = mode
			if got := state.typ(); got != stored {
				t.Fatalf("mode %d changed the stored type interface", mode)
			}
		}
	}
}
