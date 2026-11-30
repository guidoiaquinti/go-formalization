package ir

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanNameAuxFlags(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_IR_NAME_AUX_FLAGS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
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
	rows := bufio.NewScanner(f)
	for flags := range 1 << 16 {
		for replacement := range 2 {
			if !rows.Scan() {
				t.Fatalf("missing expectation for %#x -> %d: %v", flags, replacement, rows.Err())
			}
			var got []string
			for _, field := range fields {
				instance := Name{flags: bitset16(flags), Offset_: 151}
				instance.op = field.op
				old := 0
				if field.get(&instance) {
					old = 1
				}
				if instance.flags != bitset16(flags) || instance.op != field.op || instance.Offset_ != 151 {
					t.Fatalf("getter modified metadata for %#x", flags)
				}
				field.set(&instance, replacement != 0)
				if instance.op != field.op || instance.Offset_ != 151 {
					t.Fatalf("setter modified unrelated metadata for %#x", flags)
				}
				got = append(got, fmt.Sprintf("%d:%d", old, instance.flags))
			}
			if actual := strings.Join(got, ","); actual != rows.Text() {
				t.Fatalf("word %#x -> %d: got %q, want %q", flags, replacement, actual, rows.Text())
			}
		}
	}
	if rows.Scan() || rows.Err() != nil {
		t.Fatalf("unexpected trailing fixture: %v", rows.Err())
	}
	t.Log("131,072 pinned read and update scenarios per name metadata flag")
}
