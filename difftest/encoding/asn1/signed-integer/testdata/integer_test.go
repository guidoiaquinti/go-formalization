package asn1

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func canonicalIntegerSpec(n int64) []byte {
	var wide [8]byte
	binary.BigEndian.PutUint64(wide[:], uint64(n))
	i := 0
	for i < len(wide)-1 {
		leading, next := wide[i], wide[i+1]
		isRedundant := leading == 0 && next < 128 || leading == 255 && next >= 128
		if !isRedundant {
			break
		}
		i++
	}
	return wide[i:]
}

func compareCanonicalInteger(t *testing.T, rows *strings.Builder, value int64) {
	t.Helper()
	canonical := canonicalIntegerSpec(value)
	if err := checkInteger(canonical); err != nil {
		t.Fatalf("checkInteger(%x): %v", canonical, err)
	}
	decoded, err := parseInt64(canonical)
	if err != nil || decoded != value {
		t.Fatalf("parseInt64(%x) = %d, %v, want %d", canonical, decoded, err, value)
	}
	encoder := int64Encoder(value)
	length := encoder.Len()
	if length != len(canonical) {
		t.Fatalf("int64Encoder(%d).Len() = %d, want %d", value, length, len(canonical))
	}
	backing := bytes.Repeat([]byte{0xfa}, length+3)
	encoder.Encode(backing[1:])
	encoded := backing[1 : 1+length]
	if !bytes.Equal(encoded, canonical) || backing[0] != 0xfa ||
		backing[len(backing)-2] != 0xfa || backing[len(backing)-1] != 0xfa {
		t.Fatalf("int64Encoder(%d).Encode(): backing=%x, want guarded %x", value, backing, canonical)
	}
	fmt.Fprint(rows, value)
	for _, b := range canonical {
		fmt.Fprintf(rows, " %d", b)
	}
	fmt.Fprintf(rows, "|ok %d %x %d\n", length, encoded, decoded)
}

func TestGoLeanASN1SignedInteger(t *testing.T) {
	var rows strings.Builder
	for n := int64(-128); n <= 127; n++ {
		compareCanonicalInteger(t, &rows, n)
	}
	for exponent := 7; exponent <= 55; exponent += 8 {
		boundary := int64(1) << exponent
		for delta := int64(-1); delta <= 1; delta++ {
			compareCanonicalInteger(t, &rows, boundary+delta)
			compareCanonicalInteger(t, &rows, -boundary+delta)
		}
	}
	compareCanonicalInteger(t, &rows, math.MinInt64)
	compareCanonicalInteger(t, &rows, math.MaxInt64)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17_000 {
			n := int64(rng.Uint64())
			if i%2 == 0 {
				n >>= rng.IntN(63)
			}
			compareCanonicalInteger(t, &rows, n)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ASN1_SIGNED_INTEGER"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
