package ir

import (
	"bufio"
	"os"
	"testing"
)

func TestGoLeanFuncFlags(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_IR_FUNC_FLAGS_EXPECTATIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	fields := []func(*Func) bool{
		(*Func).Dupok,
		(*Func).Wrapper,
		(*Func).ABIWrapper,
		(*Func).Needctxt,
		(*Func).HasDefer,
		(*Func).InlinabilityChecked,
		(*Func).NeverReturns,
		(*Func).OpenCodedDeferDisallowed,
		(*Func).ClosureResultsLost,
		(*Func).IsPackageInit,
	}
	rows := bufio.NewScanner(file)
	for flags := range 1 << 16 {
		if !rows.Scan() {
			t.Fatalf("missing expectation for %#x: %v", flags, rows.Err())
		}
		want := rows.Bytes()
		if len(want) != len(fields) {
			t.Fatalf("unexpected fixture width: %q", want)
		}
		f := Func{flags: bitset16(flags)}
		for i, read := range fields {
			if got := read(&f); got != (want[i] == '1') {
				t.Fatalf("word %#x accessor %d: got %t, want %c", flags, i, got, want[i])
			}
			if f.flags != bitset16(flags) {
				t.Fatalf("accessor %d changed word %#x", i, flags)
			}
		}
	}
	if rows.Scan() || rows.Err() != nil {
		t.Fatalf("unexpected trailing fixture: %v", rows.Err())
	}
	t.Log("65,536 pinned flag words per accessor")
}
