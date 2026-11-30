package types

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTypeFlags(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_TYPE_FLAGS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	fields := []struct {
		get func(*Type) bool
		set func(*Type, bool)
	}{
		{(*Type).NotInHeap, (*Type).SetNotInHeap},
		{(*Type).Noalg, (*Type).SetNoalg},
		{(*Type).Deferwidth, (*Type).SetDeferwidth},
		{(*Type).Recur, (*Type).SetRecur},
		{(*Type).IsShape, (*Type).SetIsShape},
		{(*Type).HasShape, (*Type).SetHasShape},
		{(*Type).IsFullyInstantiated, (*Type).SetIsFullyInstantiated},
	}
	rows := bufio.NewScanner(f)
	for flags := range 1 << 8 {
		for replacement := range 2 {
			if !rows.Scan() {
				t.Fatalf("missing expectation for %#x -> %d: %v", flags, replacement, rows.Err())
			}
			var got []string
			for _, field := range fields {
				instance := Type{flags: bitset8(flags), kind: TINT}
				old := 0
				if field.get(&instance) {
					old = 1
				}
				if instance.flags != bitset8(flags) || instance.kind != TINT {
					t.Fatalf("getter modified state for %#x", flags)
				}
				field.set(&instance, replacement != 0)
				if instance.kind != TINT {
					t.Fatalf("setter modified kind for %#x", flags)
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
	t.Log("512 pinned read and update scenarios per flag")
}
