package gob

import (
	"math"
	"testing"
)

func TestGoLeanFloat64FromBitsReview(t *testing.T) {
	cases := []struct{ input, output uint64 }{
		{0x0000000000000080, 0x8000000000000000},
		{0x3100000000000080, 0x8000000000000031},
		{0x052a7cdd112b3850, 0x50382b11dd7c2a05},
		{0x7311f0abad07f07f, 0x7ff007adabf01173},
		{0x010000000000f8ff, 0xfff8000000000001},
	}
	for _, c := range cases {
		if got := math.Float64bits(float64FromBits(c.input)); got != c.output {
			t.Fatalf("float64FromBits(0x%016x) returned bits %016x, want %016x", c.input, got, c.output)
		}
		if roundTrip := math.Float64bits(float64FromBits(floatBits(math.Float64frombits(c.output)))); roundTrip != c.output {
			t.Fatalf("round trip for bits %016x returned %016x", c.output, roundTrip)
		}
	}
	t.Logf("%d independent literal and round-trip cases passed", len(cases)*2)
}
