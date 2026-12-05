package types

import (
	"go/ast"
	"go/token"
	"runtime"
	"testing"
)

type reviewOperandPosExpr struct {
	ast.Expr
	callback func() token.Pos
}

func (e reviewOperandPosExpr) Pos() token.Pos { return e.callback() }

func catchOperandPosPanic(call func()) (raised any) {
	defer func() { raised = recover() }()
	call()
	return nil
}

func TestGoLeanReviewOperandPos(t *testing.T) {
	state := operand{mode_: variable}
	if got := state.Pos(); got != token.NoPos {
		t.Fatalf("nil expression yielded %d", got)
	}
	if _, ok := catchOperandPosPanic(func() { (*operand)(nil).Pos() }).(runtime.Error); !ok {
		t.Fatal("expected runtime error from nil operand")
	}
	calls := 0
	state.expr = reviewOperandPosExpr{callback: func() token.Pos {
		calls++
		return -47
	}}
	state.invalidate()
	if got := state.Pos(); got != -47 || calls != 1 {
		t.Fatalf("invalidated operand yielded %d after %d calls", got, calls)
	}
	witness := new(int)
	state.expr = reviewOperandPosExpr{callback: func() token.Pos {
		calls++
		panic(witness)
	}}
	if got := catchOperandPosPanic(func() { state.Pos() }); got != witness || calls != 2 {
		t.Fatalf("callback panic identity or call count changed: panic %v, calls %d", got, calls)
	}
	state.expr = (*ast.Ident)(nil)
	if _, ok := catchOperandPosPanic(func() { state.Pos() }).(runtime.Error); !ok {
		t.Fatal("typed nil expression should delegate and panic")
	}
}
