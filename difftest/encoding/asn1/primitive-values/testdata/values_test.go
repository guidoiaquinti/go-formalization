package asn1

import (
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

// encodeFixture builds a canonical component independently of ASN.1 helpers.
func encodeFixture(value uint64) []byte {
	var padded [9]byte
	at := len(padded) - 1
	padded[at] = byte(value % 128)
	for value /= 128; value != 0; value /= 128 {
		at--
		padded[at] = 128 + byte(value%128)
	}
	return padded[at:]
}

func primitiveCase(t *testing.T, rows *strings.Builder, n int64, central int, prefix, suffix []byte) {
	t.Helper()
	component := encodeFixture(uint64(central))
	data := make([]byte, 0, len(prefix)+len(component)+len(suffix))
	data = append(data, prefix...)
	data = append(data, component...)
	data = append(data, suffix...)
	value, next, err := parseBase128Int(data, len(prefix))
	if err != nil || value != central || next != len(prefix)+len(component) {
		t.Fatalf("parseBase128Int(data=%x, offset=%d) = %d,%d,%v, want %d,%d,nil", data, len(prefix), value, next, err, central, len(prefix)+len(component))
	}
	length := base128IntLength(n)
	if want := max(1, (bits.Len64(uint64(n))+6)/7); length != want {
		t.Fatalf("base128IntLength(%d)=%d, want %d", n, length, want)
	}
	fmt.Fprintf(rows, "1 %d %d", n, len(prefix))
	for _, b := range data {
		fmt.Fprintf(rows, " %d", b)
	}
	fmt.Fprintf(rows, "|%d %d %d\n", length, value, next)
}

func TestGoLeanASN1PrimitiveValues(t *testing.T) {
	var rows strings.Builder
	for _, b := range []byte{0, 255} {
		got, err := parseBool([]byte{b})
		if err != nil || got != (b == 255) {
			t.Fatalf("parseBool(%02x) = %t,%v", b, got, err)
		}
		fmt.Fprintf(&rows, "0 %d|%t\n", b, got)
	}
	edges := []int64{0, 1, 126, 127, 128, 129, math.MaxInt64}
	for width := 14; width <= 56; width += 7 {
		edges = append(edges, 1<<width-1, 1<<width, 1<<width+1)
	}
	boundaries := 0
	for _, n := range edges {
		for _, prefix := range [][]byte{nil, encodeFixture(128), encodeFixture(math.MaxInt32)} {
			for _, suffix := range [][]byte{nil, encodeFixture(16384)} {
				primitiveCase(t, &rows, n, int(n&math.MaxInt32), prefix, suffix)
				boundaries++
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			n := rng.Int64() >> rng.IntN(63)
			central := int(rng.Uint32() >> (1 + rng.IntN(31)))
			var prefix, suffix []byte
			if rng.IntN(2) == 0 {
				prefix = encodeFixture(uint64(rng.Uint32() >> 1))
			}
			if rng.IntN(2) == 0 {
				suffix = encodeFixture(uint64(rng.Uint32() >> 1))
			}
			primitiveCase(t, &rows, n, central, prefix, suffix)
		}
	}
	t.Logf("2 Boolean profiles, %d base-128 boundaries and 51,000 seeded integer profiles", boundaries)
	if err := os.WriteFile(os.Getenv("GOLEAN_ASN1_PRIMITIVE_VALUES"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
