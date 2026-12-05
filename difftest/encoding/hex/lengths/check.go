package main

import (
	"encoding/hex"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input strings.Builder
	var expected []string
	add := func(n int) {
		encoded := int(uint(n) << 1)
		decoded := n >> 1
		if n < 0 && n&1 != 0 {
			decoded++
		}
		if enc, dec := hex.EncodedLen(n), hex.DecodedLen(n); enc != encoded || dec != decoded {
			log.Fatalf("n=%d: Go = (%d, %d), want (%d, %d)", n, enc, dec, encoded, decoded)
		}
		fmt.Fprintf(&input, "%d %d\n", strconv.IntSize, n)
		expected = append(expected, fmt.Sprintf("%d %d", encoded, decoded))
	}
	for n := -128; n <= 127; n++ {
		add(n)
	}
	for _, n := range []int{math.MinInt, math.MinInt + 1, math.MinInt/2 - 1, math.MinInt / 2,
		math.MinInt/2 + 1, math.MaxInt/2 - 1, math.MaxInt / 2, math.MaxInt/2 + 1, math.MaxInt - 1, math.MaxInt} {
		add(n)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			add(int(random.Uint64()))
		}
	}
	for i, got := range check.LeanRows("godiff-hex-lengths", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean = %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("hex.EncodedLen and hex.DecodedLen agreed on %d signed %d-bit inputs each\n", len(expected), strconv.IntSize)
}
