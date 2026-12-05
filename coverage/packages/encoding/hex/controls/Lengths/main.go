package main

import (
	"encoding/hex"
	"fmt"
	"log"
	"math"
	"strconv"
)

func saturatedDouble(n int) int {
	switch {
	case n > math.MaxInt/2:
		return math.MaxInt
	case n < math.MinInt/2:
		return math.MinInt
	default:
		return n * 2
	}
}

func main() {
	cases := []struct{ n, encoded, decoded int }{
		{math.MinInt, 0, math.MinInt / 2},
		{math.MinInt + 1, 2, math.MinInt/2 + 1},
		{math.MinInt/2 - 1, math.MaxInt - 1, math.MinInt / 4},
		{math.MinInt / 2, math.MinInt, math.MinInt / 4},
		{math.MaxInt / 2, math.MaxInt - 1, math.MaxInt / 4},
		{math.MaxInt/2 + 1, math.MinInt, math.MaxInt/4 + 1},
		{math.MaxInt, -2, math.MaxInt / 2},
		{-3, -6, -1},
		{-1, -2, 0},
	}
	var saturationMisses, floorMisses int
	for _, c := range cases {
		if got := hex.EncodedLen(c.n); got != c.encoded {
			log.Fatalf("EncodedLen(%d) = %d, want %d", c.n, got, c.encoded)
		}
		if got := hex.DecodedLen(c.n); got != c.decoded {
			log.Fatalf("DecodedLen(%d) = %d, want %d", c.n, got, c.decoded)
		}
		if saturatedDouble(c.n) != c.encoded {
			saturationMisses++
		}
		if c.n>>1 != c.decoded {
			floorMisses++
		}
	}
	if saturationMisses != 5 || floorMisses != 4 {
		log.Fatalf("mutant mismatches: saturation=%d, floor=%d; want 5 and 4", saturationMisses, floorMisses)
	}
	fmt.Printf("%d signed %d-bit boundary controls passed, rejecting saturation %d times and floor division %d times\n",
		len(cases), strconv.IntSize, saturationMisses, floorMisses)
}
