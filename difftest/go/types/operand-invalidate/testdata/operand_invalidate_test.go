package types

import (
	"fmt"
	"go/ast"
	"go/constant"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanOperandInvalidate(t *testing.T) {
	var rows strings.Builder
	for mode := range 256 {
		for metadata, state := range []operand{
			{},
			{expr: ast.NewIdent("x"), typ_: Typ[Int], val: constant.MakeInt64(17), id: 1},
		} {
			state.mode_ = operandMode(mode)
			before := state
			state.invalidate()
			if state.expr != before.expr || state.typ_ != before.typ_ || state.val != before.val || state.id != before.id {
				t.Fatalf("mode %d metadata %d: invalidate altered another field", mode, metadata)
			}
			fmt.Fprintf(&rows, "%d %d|%d %d\n", mode, metadata, state.mode_, metadata)
		}
	}
	func() {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("typed nil operand did not panic with runtime.Error")
			}
			fmt.Fprintln(&rows, "-1|panic")
		}()
		(*operand)(nil).invalidate()
	}()
	if err := os.WriteFile(os.Getenv("GOLEAN_OPERAND_INVALIDATE_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
