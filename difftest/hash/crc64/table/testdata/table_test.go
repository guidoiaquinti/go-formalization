package crc64

import (
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

// Divide the reflected byte times x^64 by the normal-order polynomial.
// The implicit x^64 coefficient cancels at each step.
func goLeanNormalRemainder(poly uint64, b byte) uint64 {
	divisor := bits.Reverse64(poly)
	remainder := uint64(bits.Reverse8(b)) << 56
	for range 8 {
		top := remainder >> 63
		remainder <<= 1
		remainder ^= (0 - top) & divisor
	}
	return bits.Reverse64(remainder)
}

func TestGoLeanCrc64Table(t *testing.T) {
	var rows strings.Builder
	observe := func(poly uint64) {
		direct, public, next := makeTable(poly), MakeTable(poly), MakeTable(poly)
		cached := poly == ISO || poly == ECMA
		if (public == next) != cached || direct == public {
			t.Fatalf("polynomial %#x: incorrect table sharing", poly)
		}
		fmt.Fprintf(&rows, "%d|%t", poly, cached)
		for index := range 256 {
			want := goLeanNormalRemainder(poly, byte(index))
			if direct[index] != want || public[index] != want {
				t.Fatalf("polynomial %#x index %d: make=%#x Make=%#x want %#x", poly, index, direct[index], public[index], want)
			}
			fmt.Fprintf(&rows, " %d:%d", direct[index], public[index])
		}
		rows.WriteByte('\n')
	}
	for _, poly := range []uint64{0, 1, 1 << 63, math.MaxUint64, ISO, ECMA, ISO ^ 1} {
		observe(poly)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 66 {
			observe(random.Uint64())
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CRC64_TABLE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
