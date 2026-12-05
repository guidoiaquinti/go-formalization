package types

import (
	"go/ast"
	"runtime"
	"testing"
)

func TestGoLeanReviewOperandIsNil(t *testing.T) {
	canonical := Universe.Lookup("nil").Type()
	copyOfBasic := *Typ[UntypedNil]
	x := operand{mode_: value, typ_: canonical, expr: ast.NewIdent("unrelated")}
	if !x.isNil() {
		t.Fatal("canonical untyped nil should satisfy value mode")
	}
	x.typ_ = &copyOfBasic
	if x.isNil() {
		t.Fatal("copy of the descriptor must not satisfy identity comparison")
	}
	x.typ_ = canonical
	x.mode_ = nilvalue
	if x.isNil() {
		t.Fatal("types2-specific nil mode must not pass in go/types")
	}
	x.mode_ = value
	if !x.isNil() {
		t.Fatal("returning to value mode should restore the result")
	}
	defer func() {
		if _, ok := recover().(runtime.Error); !ok {
			t.Fatal("nil operand should panic with a runtime error")
		}
	}()
	(*operand)(nil).isNil()
}
