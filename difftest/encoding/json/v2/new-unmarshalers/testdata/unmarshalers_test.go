package json

import "testing"

func TestGoLeanNewUnmarshalers(t *testing.T) {
	goLeanCheckTypedInputs(t, func(codes [3]int, expected string) {
		if got := goLeanJoinTyped(t, codes, newUnmarshalers); got != expected {
			t.Fatalf("codes %v: got %q, want %q", codes, got, expected)
		}
	})
}
