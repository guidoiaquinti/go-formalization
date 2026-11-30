package ir

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFuncFlagSetters(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_FUNC_FLAG_SETTERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	updates := []func(*Func, bool){
		(*Func).SetDupok,
		(*Func).SetWrapper,
		(*Func).SetABIWrapper,
		(*Func).SetNeedctxt,
		(*Func).SetHasDefer,
		(*Func).SetInlinabilityChecked,
		(*Func).SetNeverReturns,
		(*Func).SetOpenCodedDeferDisallowed,
		(*Func).SetClosureResultsLost,
		(*Func).SetIsPackageInit,
	}
	rows := bufio.NewScanner(f)
	for flags := range 1 << 16 {
		for replacement := range 2 {
			if !rows.Scan() {
				t.Fatalf("missing expectation for %#x -> %d: %v", flags, replacement, rows.Err())
			}
			actual := make([]string, len(updates))
			for i, update := range updates {
				instance := Func{flags: bitset16(flags)}
				instance.op = ODCLFUNC
				update(&instance, replacement != 0)
				if instance.op != ODCLFUNC {
					t.Fatalf("setter changed operation for %#x", flags)
				}
				actual[i] = strconv.Itoa(int(instance.flags))
			}
			if got := strings.Join(actual, ","); got != rows.Text() {
				t.Fatalf("word %#x -> %d: got %q, want %q", flags, replacement, got, rows.Text())
			}
		}
	}
	if rows.Scan() || rows.Err() != nil {
		t.Fatalf("unexpected trailing fixture: %v", rows.Err())
	}
	t.Log("131,072 pinned update scenarios per function metadata flag")
}
