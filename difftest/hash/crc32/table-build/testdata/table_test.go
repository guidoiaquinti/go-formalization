package crc32

import (
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

// Divide in normal bit order, keeping the high bit before each shift.
func goLeanNormalRemainder(poly uint32, index byte, rounds int) uint32 {
	divisor := bits.Reverse32(poly)
	remainder := uint32(bits.Reverse8(index)) << 24
	for range rounds {
		top := remainder >> 31
		remainder = (remainder << 1) ^ ((0 - top) & divisor)
	}
	return bits.Reverse32(remainder)
}

func TestGoLeanCRC32TableBuild(t *testing.T) {
	var rows strings.Builder
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("simplePopulateTable with a nil destination did not panic")
			}
		}()
		simplePopulateTable(IEEE, nil)
	}()
	fmt.Fprintf(&rows, "0 %d 0|panic\n", IEEE)
	observe := func(poly, old uint32) {
		t.Helper()
		var dest Table
		for i := range dest {
			dest[i] = old
		}
		simplePopulateTable(poly, &dest)
		slicing := slicingMakeTable(poly)
		fmt.Fprintf(&rows, "1 %d %d|", poly, old)
		for index, got := range dest {
			if want := goLeanNormalRemainder(poly, byte(index), 8); got != want {
				t.Fatalf("simplePopulateTable(poly=%#x, index=%d): got %#x, want %#x", poly, index, got, want)
			}
			if index != 0 {
				rows.WriteByte(' ')
			}
			fmt.Fprint(&rows, got)
		}
		for layer, values := range slicing {
			for index, got := range values {
				if want := goLeanNormalRemainder(poly, byte(index), 8*(layer+1)); got != want {
					t.Fatalf("slicingMakeTable(poly=%#x, row=%d, index=%d): got %#x, want %#x", poly, layer, index, got, want)
				}
				fmt.Fprintf(&rows, " %d", got)
			}
		}
		rows.WriteByte('\n')
	}

	for _, poly := range []uint32{0, 1, 0x80000000, IEEE, Castagnoli, Koopman, math.MaxUint32} {
		observe(poly, 0xff81a579)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 66 {
			observe(rng.Uint32(), rng.Uint32())
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CRC32_TABLE_BUILD_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
