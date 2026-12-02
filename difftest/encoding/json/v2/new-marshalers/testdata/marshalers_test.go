package json

import "testing"

func TestGoLeanNewMarshalers(t *testing.T) {
	goLeanCheckTypedInputs(t, func(codes [3]int, expected string) {
		if got := goLeanJoinTyped(t, codes, newMarshalers); got != expected {
			t.Fatalf("codes %v: got %q, want %q", codes, got, expected)
		}
	})
}
