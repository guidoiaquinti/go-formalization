package gob

import (
	"math"
	"testing"
)

func TestGoLeanFloatBitsReview(t *testing.T) {
	cases := []struct{ word, reversed uint64 }{
		{0x8000000000000000, 0x0000000000000080},
		{0x00000000000000a1, 0xa100000000000000},
		{0x0102040810204080, 0x8040201008040201},
		{0x7ff00123456789ab, 0xab8967452301f07f},
		{0xfff8fedcba987650, 0x507698badcfef8ff},
	}
	for _, c := range cases {
		if got := floatBits(math.Float64frombits(c.word)); got != c.reversed {
			t.Fatalf("floatBits(%016x) = %016x, want %016x", c.word, got, c.reversed)
		}
		if got := floatBits(math.Float64frombits(c.reversed)); got != c.word {
			t.Fatalf("floatBits(%016x) = %016x, want %016x", c.reversed, got, c.word)
		}
	}
	t.Logf("%d independent literal reversal calls passed", len(cases)*2)
}
