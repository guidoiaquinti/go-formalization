package types

import "testing"

func TestGoLeanTypesBtoi(t *testing.T) {
	for _, test := range []struct {
		input bool
		want  int
	}{
		{false, 0},
		{true, 1},
	} {
		if got := btoi(test.input); got != test.want {
			t.Errorf("btoi(%t) = %d, want %d", test.input, got, test.want)
		}
	}
}
