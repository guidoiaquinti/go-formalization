package asn1

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func canonicalBigIntegerSpec(n *big.Int) []byte {
	// For nonnegative n, count the magnitude and a sign bit. For negative n
	// use the magnitude of the bitwise complement to count the sign bits.
	magnitude := new(big.Int).Set(n)
	if n.Sign() < 0 {
		magnitude.Not(magnitude)
	}
	size := (magnitude.BitLen() + 8) / 8
	modulus := new(big.Int).Lsh(big.NewInt(1), uint(size*8))
	residue := new(big.Int).Mod(n, modulus)
	return residue.FillBytes(make([]byte, size))
}

func compareBigInteger(t *testing.T, rows *strings.Builder, value *big.Int) {
	t.Helper()
	canonical := canonicalBigIntegerSpec(value)
	originalValue := value.String()
	encoder, err := makeBigInt(value)
	if err != nil || encoder.Len() != len(canonical) || value.String() != originalValue {
		t.Fatalf("makeBigInt(%s) = %v, %v, want %d bytes and unchanged input", originalValue, encoder, err, len(canonical))
	}
	backing := bytes.Repeat([]byte{0xfa}, len(canonical)+2)
	encoded := backing[1 : len(backing)-1]
	encoder.Encode(encoded)
	if !bytes.Equal(encoded, canonical) || backing[0] != 0xfa || backing[len(backing)-1] != 0xfa {
		t.Fatalf("makeBigInt(%s): guarded encoding %x, want %x", originalValue, backing, canonical)
	}
	initial := bytes.Clone(canonical)
	decoded, err := parseBigInt(canonical)
	if err != nil || decoded.Cmp(value) != 0 || !bytes.Equal(canonical, initial) {
		t.Fatalf("parseBigInt(%x) = %v, %v, want %s and unchanged input", initial, decoded, err, originalValue)
	}
	value32, err := parseInt32(canonical)
	var outcome string
	if value.IsInt64() && value.Int64() >= math.MinInt32 && value.Int64() <= math.MaxInt32 {
		if err != nil || value32 != int32(value.Int64()) {
			t.Fatalf("parseInt32(%x) = %d, %v, want %s", canonical, value32, err, originalValue)
		}
		outcome = strconv.FormatInt(int64(value32), 10)
	} else {
		var structural StructuralError
		if value32 != 0 || !errors.As(err, &structural) || structural.Msg != "integer too large" {
			t.Fatalf("parseInt32(%x) = %d, %v, want a range error", canonical, value32, err)
		}
		outcome = structural.Msg
	}
	fmt.Fprint(rows, originalValue)
	for _, b := range canonical {
		fmt.Fprintf(rows, " %d", b)
	}
	fmt.Fprintf(rows, "|%d %x %s %s\n", encoder.Len(), encoded, decoded, outcome)
}

func TestGoLeanASN1BigInteger(t *testing.T) {
	var rows strings.Builder
	boundaries := 0
	for n := int64(-128); n <= 127; n++ {
		compareBigInteger(t, &rows, big.NewInt(n))
		boundaries++
	}
	for exponent := 7; exponent <= 511; exponent += 8 {
		boundary := new(big.Int).Lsh(big.NewInt(1), uint(exponent))
		for _, sign := range []int64{-1, 1} {
			for delta := int64(-1); delta <= 1; delta++ {
				n := new(big.Int).Mul(boundary, big.NewInt(sign))
				n.Add(n, big.NewInt(delta))
				compareBigInteger(t, &rows, n)
				boundaries++
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17_000 {
			n := new(big.Int)
			switch i % 3 {
			case 0:
				n.SetInt64(int64(int32(rng.Uint32())))
			case 1:
				n.SetInt64(int64(rng.Uint64()) >> rng.IntN(63))
			case 2:
				raw := make([]byte, 1+rng.IntN(64))
				for i := range raw {
					raw[i] = byte(rng.Uint32())
				}
				n.SetBytes(raw)
				if rng.IntN(2) == 0 {
					n.Neg(n)
				}
			}
			compareBigInteger(t, &rows, n)
		}
	}
	t.Logf("%d boundaries and 51,000 seeded canonical integer profiles", boundaries)
	if err := os.WriteFile(os.Getenv("GOLEAN_ASN1_BIG_INTEGER"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
