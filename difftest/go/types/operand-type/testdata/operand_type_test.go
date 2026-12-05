package types

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanOperandType(t *testing.T) {
	var rows strings.Builder
	var typedNil *Basic
	types := []Type{
		nil, typedNil, Typ[Invalid], Typ[Int], Typ[UntypedString],
		NewPointer(Typ[Int]), NewSlice(Typ[Int]), NewArray(Typ[Int], 3),
		NewMap(Typ[String], Typ[Int]), NewChan(SendRecv, Typ[Int]),
		NewStruct(nil, nil), NewInterfaceType(nil, nil).Complete(),
	}
	for mode := range 256 {
		for token, stored := range types {
			state := operand{mode_: operandMode(mode), typ_: stored}
			if got := state.typ(); got != stored {
				t.Fatalf("mode %d type fixture %d: type interface identity changed", mode, token)
			}
			fmt.Fprintf(&rows, "%d %d|%d\n", mode, token, token)
		}
	}
	func() {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("typed nil operand did not panic with runtime.Error")
			}
			fmt.Fprintln(&rows, "-1|panic")
		}()
		_ = (*operand)(nil).typ()
	}()
	if err := os.WriteFile(os.Getenv("GOLEAN_OPERAND_TYPE_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
