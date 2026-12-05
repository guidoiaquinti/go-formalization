package base32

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

func goLeanLengthOracle(n int, pad rune) (int64, int64) {
	// Normalize to the unsigned residue, then recover the signed Go int.
	modulus := new(big.Int).Lsh(big.NewInt(1), strconv.IntSize)
	half := new(big.Int).Rsh(new(big.Int).Set(modulus), 1)
	wrap := func(value *big.Int) *big.Int {
		result := new(big.Int).Mod(value, modulus)
		if result.Cmp(half) >= 0 {
			result.Sub(result, modulus)
		}
		return result
	}
	word := big.NewInt(int64(n))
	if pad != NoPadding {
		numerator := wrap(new(big.Int).Add(word, big.NewInt(4)))
		encoded := numerator.Quo(numerator, big.NewInt(5)).Mul(numerator, big.NewInt(8))
		decoded := new(big.Int).Quo(word, big.NewInt(8))
		decoded.Mul(decoded, big.NewInt(5))
		return wrap(encoded).Int64(), decoded.Int64()
	}
	var whole, partial big.Int
	whole.QuoRem(word, big.NewInt(5), &partial)
	whole.Mul(&whole, big.NewInt(8))
	partial.Mul(&partial, big.NewInt(8)).Add(&partial, big.NewInt(4)).Quo(&partial, big.NewInt(5))
	encoded := wrap(whole.Add(&whole, &partial)).Int64()
	// The full-block term is integral, and both terms have the same sign.
	// Thus raw decoding is equivalent to truncating the full product / 8.
	whole.Mul(word, big.NewInt(5)).Quo(&whole, big.NewInt(8))
	return encoded, whole.Int64()
}

func TestGoLeanBase32Lengths(t *testing.T) {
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
			math.MaxInt/8*5 - 1, math.MaxInt / 4 * 3, math.MaxInt/8*5 + 1, -math.MaxInt/8*5 - 1, -math.MaxInt / 4 * 3, -math.MaxInt/8*5 + 1,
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
	if err := os.WriteFile(os.Getenv("GOLEAN_BASE32_LENGTHS_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
