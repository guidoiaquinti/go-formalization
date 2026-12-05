package types

import (
	"fmt"
	"go/ast"
	"go/token"
	"math"
	"os"
	"runtime"
	"strings"
	"testing"
)

type operandPositionExpr struct {
	ast.Expr
	call func() token.Pos
}

func (x operandPositionExpr) Pos() token.Pos { return x.call() }

type operandPositionPanic struct{ position token.Pos }

func TestGoLeanOperandPos(t *testing.T) {
	var rows strings.Builder
	nilCall := func() (panicValue any) {
		defer func() { panicValue = recover() }()
		(*operand)(nil).Pos()
		return nil
	}
	if _, ok := nilCall().(runtime.Error); !ok {
		t.Fatal("typed nil operand did not panic with runtime.Error")
	}
	fmt.Fprintln(&rows, "-1|0 receiver-panic")
	record := func(x *operand, kind int, position token.Pos) {
		t.Helper()
		expectedCalls := 0
		expected := fmt.Sprintf("pos %d", position)
		calls := 0
		panicToken := &operandPositionPanic{position: position}
		switch kind {
		case 0:
			x.expr = nil
		case 1:
			x.expr = &ast.Ident{Name: "fixture", NamePos: position}
		case 2:
			x.expr = operandPositionExpr{call: func() token.Pos { calls++; return position }}
			expectedCalls = 1
		case 3:
			x.expr = operandPositionExpr{call: func() token.Pos { calls++; panic(panicToken) }}
			expectedCalls = 1
			expected = fmt.Sprintf("expression-panic %d", position)
		case 4:
			x.expr = (*ast.Ident)(nil)
			expected = fmt.Sprintf("expression-panic %d", position)
		default:
			t.Fatalf("unexpected expression kind %d", kind)
		}
		before := *x
		var got token.Pos
		panicValue := func() (failure any) {
			defer func() { failure = recover() }()
			got = x.Pos()
			return nil
		}()
		actual := fmt.Sprintf("pos %d", got)
		switch kind {
		case 3:
			if panicValue != panicToken {
				t.Fatalf("callback panic = %v, want the original panic token", panicValue)
			}
			actual = fmt.Sprintf("expression-panic %d", position)
		case 4:
			if _, ok := panicValue.(runtime.Error); !ok {
				t.Fatalf("typed nil expression panic = %v, want runtime.Error", panicValue)
			}
			actual = fmt.Sprintf("expression-panic %d", position)
		default:
			if panicValue != nil {
				t.Fatalf("unexpected expression panic: %v", panicValue)
			}
		}
		if actual != expected || calls != expectedCalls || x.mode_ != before.mode_ || x.typ_ != before.typ_ {
			t.Fatalf("mode=%d kind=%d: %s after %d callback calls, want %s and %d calls", before.mode_, kind, actual, calls, expected, expectedCalls)
		}
		// Native callback counting is possible for the synthetic expression.
		// The method's expression branch is also determined for an ast.Ident.
		delegated := 0
		if kind != 0 {
			delegated = 1
		}
		fmt.Fprintf(&rows, "%d %d %d|%d %s\n", before.mode_, kind, position, delegated, actual)
	}
	for mode := range 256 {
		x := operand{mode_: operandMode(mode), typ_: Typ[Int]}
		record(&x, 0, token.NoPos)
		for _, position := range []token.Pos{math.MinInt, -22, -1, token.NoPos, 1, 7, math.MaxInt} {
			record(&x, 1, position)
			record(&x, 2, position)
		}
		record(&x, 3, 37)
		record(&x, 4, 38)
	}
	// The pinned method delegates with a present expression even after the
	// actual invalidate method has changed its mode to the invalid sentinel.
	invalidated := operand{mode_: variable, expr: &ast.Ident{Name: "retained", NamePos: 19}}
	expression := invalidated.expr
	invalidated.invalidate()
	point := invalidated.Pos()
	if invalidated.expr != expression || point != 19 {
		t.Fatal("invalidate altered the observable position of a retained expression")
	}
	fmt.Fprintf(&rows, "%d 1 19|1 pos %d\n", invalidated.mode_, point)
	if err := os.WriteFile(os.Getenv("GOLEAN_OPERAND_POS"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
