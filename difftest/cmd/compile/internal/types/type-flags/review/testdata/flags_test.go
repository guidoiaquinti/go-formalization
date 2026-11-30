package types

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanReviewTypeFlags(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_REVIEW_TYPE_FLAGS"))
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
	count := 0
	for rows.Scan() {
		var flags, replacement uint8
		var want string
		if _, err := fmt.Sscan(rows.Text(), &flags, &replacement, &want); err != nil {
			t.Fatal(err)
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
		if actual := strings.Join(got, ","); actual != want {
			t.Fatalf("word %#x -> %d: got %q, want %q", flags, replacement, actual, want)
		}
		count++
	}
	if err := rows.Err(); err != nil || count != 4 {
		t.Fatalf("read %d fixtures, error %v", count, err)
	}
}
