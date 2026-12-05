package gob

import (
	"math"
	"testing"
)

func TestGoLeanToIntReview(t *testing.T) {
	cases := []struct {
		word uint64
		want int64
	}{
		{0, 0}, {1, -1}, {2, 1}, {3, -2},
		{0x0000000100000000, 2147483648},
		{0x0000000100000001, -2147483649},
		{0x8000000000000000, 4611686018427387904},
		{0x8000000000000001, -4611686018427387905},
		{0xfffffffffffffffd, math.MinInt64 + 1},
		{0xfffffffffffffffe, math.MaxInt64},
		{0xffffffffffffffff, math.MinInt64},
	}
	for _, c := range cases {
		if got := toInt(c.word); got != c.want {
			t.Fatalf("toInt(0x%016x) = %d, want %d", c.word, got, c.want)
		}
	}
	t.Logf("%d independent literal signed-word expectations passed", len(cases))
}
