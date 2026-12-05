package types

import (
	"go/ast"
	"go/constant"
	"runtime"
	"testing"
)

func TestGoLeanReviewOperandMode(t *testing.T) {
	witnesses := []struct {
		stored operandMode
		valid  bool
	}{
		{invalid, false},
		{novalue, true},
		{constant_, true},
		{cgofunc, true},
		{cgofunc + 1, true},
		{128, true},
		{255, true},
	}
	modeMismatches, validMismatches := 0, 0
	for _, w := range witnesses {
		x := operand{
			mode_: w.stored,
			expr:  ast.NewIdent("operandFixture"),
			typ_:  Typ[Int],
			val:   constant.MakeInt64(99),
		}
		if x.mode() != w.stored || x.isValid() != w.valid {
			t.Fatalf("stored byte %d: mode=%d valid=%t", w.stored, x.mode(), x.isValid())
		}
		if w.stored&127 != w.stored {
			modeMismatches++
		}
		if (invalid < w.stored && w.stored <= cgofunc) != w.valid {
			validMismatches++
		}
	}
	if modeMismatches != 2 || validMismatches != 3 {
		t.Fatalf("mutation mismatches: masked mode=%d, named validity=%d", modeMismatches, validMismatches)
	}
	var nilOperand *operand
	requirePanic := func(name string, call func()) {
		t.Helper()
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Errorf("typed nil %s did not raise a runtime panic", name)
			}
		}()
		call()
	}
	requirePanic("mode", func() { nilOperand.mode() })
	requirePanic("isValid", func() { nilOperand.isValid() })
}
