package base64

import (
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func goLeanIntWrap(n *big.Int) int64 {
	if strconv.IntSize == 32 {
		return int64(int32(n.Uint64()))
	}
	return int64(n.Uint64())
}

func goLeanLengthOracle(n int, pad rune) (int64, int64) {
	// Quo and Rem implement truncation toward zero. Wrapping the padded
	// numerator separately accounts for Go's intermediate int overflow.
	x := big.NewInt(int64(n))
	var full, rem big.Int
	if pad == NoPadding {
		full.QuoRem(x, big.NewInt(3), &rem)
		full.Mul(&full, big.NewInt(4))
		rem.Mul(&rem, big.NewInt(8)).Add(&rem, big.NewInt(5)).Quo(&rem, big.NewInt(6))
		full.Add(&full, &rem)
	} else {
		rounded := int64(n + 2)
		full.Quo(big.NewInt(rounded), big.NewInt(3)).Mul(&full, big.NewInt(4))
	}
	signedWrap := func(v *big.Int) int64 {
		if v.Sign() < 0 {
			var modulus big.Int
			modulus.Lsh(big.NewInt(1), strconv.IntSize)
			return goLeanIntWrap(new(big.Int).Mod(v, &modulus))
		}
		return goLeanIntWrap(v)
	}
	encoded := signedWrap(&full)
	full.QuoRem(x, big.NewInt(4), &rem)
	full.Mul(&full, big.NewInt(3))
	if pad == NoPadding {
		rem.Mul(&rem, big.NewInt(6)).Quo(&rem, big.NewInt(8))
		full.Add(&full, &rem)
	}
	return encoded, signedWrap(&full)
}

func TestGoLeanBase64Lengths(t *testing.T) {
	var rows strings.Builder
	pads := []rune{NoPadding, StdPadding, '~', 0xff}
	observe := func(n int, pad rune) {
		encoding := StdEncoding.WithPadding(pad)
		wantEnc, wantDec := goLeanLengthOracle(n, pad)
		encoded, decoded, direct := encoding.EncodedLen(n), encoding.DecodedLen(n), decodedLen(n, pad)
		if int64(encoded) != wantEnc || int64(decoded) != wantDec || int64(direct) != wantDec {
			t.Fatalf("length %d pad %d: got (%d,%d,%d), want (%d,%d,%d)", n, pad, encoded, decoded, direct, wantEnc, wantDec, wantDec)
		}
		if n >= 0 && n <= 32 {
			wire := encoding.EncodeToString(make([]byte, n))
			if len(wire) != encoded || encoding.DecodedLen(len(wire)) < n {
				t.Fatalf("wire length for %d bytes with pad %d: %d bytes", n, pad, len(wire))
			}
		}
		fmt.Fprintf(&rows, "%d %d %d|%d %d %d\n", strconv.IntSize, n, pad, encoded, direct, decoded)
	}
	for _, pad := range pads {
		for n := -12; n <= 12; n++ {
			observe(n, pad)
		}
		for _, n := range []int{math.MinInt, math.MinInt + 1, math.MinInt + 2, math.MaxInt - 2, math.MaxInt - 1, math.MaxInt,
			math.MaxInt/4*3 - 1, math.MaxInt / 4 * 3, math.MaxInt/4*3 + 1, -math.MaxInt/4*3 - 1, -math.MaxInt / 4 * 3, -math.MaxInt/4*3 + 1,
		} {
			observe(n, pad)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			observe(int(random.Uint64()), pads[j%len(pads)])
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_BASE64_LENGTHS_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
