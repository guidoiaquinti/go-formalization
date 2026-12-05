package base64

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func goLeanAssembleOracle(digits []byte, wordBits int) (uint64, bool) {
	var seen [8]bool
	var output uint64
	for j, digit := range digits {
		for bit := range 8 {
			if digit&(1<<bit) == 0 {
				continue
			}
			seen[bit] = true
			position := wordBits - 6*(j+1) + bit
			if position < wordBits {
				output |= 1 << position
			}
		}
	}
	for _, present := range seen {
		if !present {
			return output, true
		}
	}
	return 0, false
}

func TestGoLeanBase64Assemble(t *testing.T) {
	var rows strings.Builder
	observe := func(d [8]byte) {
		small, smallOK := assemble32(d[0], d[1], d[2], d[3])
		large, largeOK := assemble64(d[0], d[1], d[2], d[3], d[4], d[5], d[6], d[7])
		wantSmall, wantSmallOK := goLeanAssembleOracle(d[:4], 32)
		wantLarge, wantLargeOK := goLeanAssembleOracle(d[:], 64)
		if uint64(small) != wantSmall || smallOK != wantSmallOK || large != wantLarge || largeOK != wantLargeOK {
			t.Fatalf("indices %x: got (%#x,%t,%#x,%t), want (%#x,%t,%#x,%t)",
				d, small, smallOK, large, largeOK, wantSmall, wantSmallOK, wantLarge, wantLargeOK)
		}
		for i, value := range d {
			if i != 0 {
				rows.WriteByte(' ')
			}
			fmt.Fprint(&rows, value)
		}
		fmt.Fprintf(&rows, "|%d %t %d %t\n", small, smallOK, large, largeOK)
	}
	for i := range 8 {
		for value := range 256 {
			var digits [8]byte
			digits[i] = byte(value)
			observe(digits)
		}
	}
	observe([8]byte{0x55, 0xaa})
	observe([8]byte{0x3f, 0x3f, 0x3f, 0x3f, 0x3f, 0x3f, 0x3f, 0x3f})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			var digits [8]byte
			for i := range digits {
				digits[i] = byte(random.Uint32())
				if j%3 != 0 {
					digits[i] &= 63
				}
			}
			if j%3 == 2 {
				digits[random.IntN(len(digits))] = 255
			}
			observe(digits)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_BASE64_ASSEMBLE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
