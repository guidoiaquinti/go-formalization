package rand_test

import (
	"math"
	"math/rand"
	"testing"
)

func TestGoLeanV1AbsInt32Review(t *testing.T) {
	cases := []struct {
		input int32
		want  uint32
	}{
		{0, 0},
		{math.MaxInt32, math.MaxInt32},
		{math.MinInt32, 1 << 31},
		{math.MinInt32 + 1, math.MaxInt32},
		{-1, 1},
	}
	var saturation, clearedSign int
	for _, c := range cases {
		if got := rand.GoLeanV1AbsInt32(c.input); got != c.want {
			t.Errorf("absInt32(%d) = %d, want %d", c.input, got, c.want)
		}
		if min(c.want, math.MaxInt32) != c.want {
			saturation++
		}
		if uint32(c.input)&math.MaxInt32 != c.want {
			clearedSign++
		}
	}
	if saturation != 1 || clearedSign != 3 {
		t.Fatalf("mutant mismatches = %d/%d, want 1/3", saturation, clearedSign)
	}
	t.Log("five boundary cases passed; saturation and sign-bit clearing detected")
}
