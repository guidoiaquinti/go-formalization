package types

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"runtime"
	"testing"
)

func TestGoLeanReviewOperandInvalidate(t *testing.T) {
	probe := func(invalidate func(*operand)) (modeErrors, metadataErrors int) {
		for _, mode := range []operandMode{invalid, novalue, constant_, 128, 255} {
			state := operand{
				mode_: mode,
				expr: &ast.BinaryExpr{
					X: ast.NewIdent("left"), Op: token.ADD, Y: ast.NewIdent("right"),
				},
				typ_: NewPointer(Typ[String]),
				val:  constant.MakeString(fmt.Sprint(mode)),
				id:   builtinId(7),
			}
			before := state
			for range 2 {
				invalidate(&state)
				if state.mode_ != invalid {
					modeErrors++
				}
				if state.expr != before.expr || state.typ_ != before.typ_ || state.val != before.val || state.id != before.id {
					metadataErrors++
				}
			}
		}
		return modeErrors, metadataErrors
	}
	if modeErrors, metadataErrors := probe((*operand).invalidate); modeErrors != 0 || metadataErrors != 0 {
		t.Fatalf("pinned invalidate mismatches: mode=%d metadata=%d", modeErrors, metadataErrors)
	}
	if modeErrors, metadataErrors := probe(func(x *operand) { x.mode_ = novalue }); modeErrors != 10 || metadataErrors != 0 {
		t.Fatalf("wrong-mode mutant mismatches: mode=%d metadata=%d", modeErrors, metadataErrors)
	}
	if modeErrors, metadataErrors := probe(func(x *operand) { *x = operand{} }); modeErrors != 0 || metadataErrors != 10 {
		t.Fatalf("clear-full-operand mutant mismatches: mode=%d metadata=%d", modeErrors, metadataErrors)
	}
	defer func() {
		if _, ok := recover().(runtime.Error); !ok {
			t.Fatal("typed nil invalidate did not raise a runtime panic")
		}
	}()
	(*operand)(nil).invalidate()
}
