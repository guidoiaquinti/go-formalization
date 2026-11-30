package ir

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanNameAuxFlagLiterals(t *testing.T) {
	fields := []struct {
		get func(*Name) bool
		set func(*Name, bool)
		op  Op
	}{
		{(*Name).Readonly, (*Name).setReadonly, ONAME},
		{(*Name).Needzero, (*Name).SetNeedzero, ONAME},
		{(*Name).IsOutputParamHeapAddr, (*Name).SetIsOutputParamHeapAddr, ONAME},
		{(*Name).IsOutputParamInRegisters, (*Name).SetIsOutputParamInRegisters, ONAME},
		{(*Name).OpenDeferSlot, (*Name).SetOpenDeferSlot, ONAME},
		{(*Name).Libfuzzer8BitCounter, (*Name).SetLibfuzzer8BitCounter, ONAME},
		{(*Name).Alias, (*Name).SetAlias, OTYPE},
	}
	for _, row := range strings.Split(strings.TrimSpace(os.Getenv("GOLEAN_IR_AUX_FLAGS_REVIEW")), "\n") {
		var flags uint16
		var next uint8
		var want string
		if _, err := fmt.Sscan(row, &flags, &next, &want); err != nil {
			t.Fatal(err)
		}
		var out []string
		for i, f := range fields {
			n := &Name{flags: bitset16(flags), Offset_: -473}
			n.op = f.op
			before := f.get(n)
			old := 0
			if before {
				old = 1
			}
			f.set(n, next != 0)
			out = append(out, fmt.Sprintf("%d:%d", old, n.flags))
			first := n.flags
			f.set(n, next != 0)
			if n.flags != first || f.get(n) != (next != 0) {
				t.Fatalf("flag %d setter not idempotent or getter disagreed", i)
			}
			f.set(n, before)
			if n.flags != bitset16(flags) || n.op != f.op || n.Offset_ != -473 {
				t.Fatalf("flag %d failed to preserve or restore metadata", i)
			}
		}
		if got := strings.Join(out, ","); got != want {
			t.Fatalf("word %#x -> %d: %q, want %q", flags, next, got, want)
		}
	}
}
