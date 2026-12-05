package types

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanOperandMode(t *testing.T) {
	var rows strings.Builder
	var absent *operand
	observeNil := func(call func()) (out string) {
		defer func() {
			if fault := recover(); fault != nil {
				if _, ok := fault.(runtime.Error); !ok {
					panic(fault)
				}
				out = "panic"
			}
		}()
		call()
		return "returned"
	}
	fmt.Fprintf(&rows, "-1|%s %s\n",
		observeNil(func() { absent.mode() }), observeNil(func() { absent.isValid() }))
	for mode := range 256 {
		x := &operand{mode_: operandMode(mode)}
		fmt.Fprintf(&rows, "%d|%d %t\n", mode, x.mode(), x.isValid())
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_OPERAND_MODE_OUTPUT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
