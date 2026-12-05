package asn1

import (
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func base128Spec(value uint64) []byte {
	var reversed []byte
	reversed = append(reversed, byte(value%128))
	for value /= 128; value != 0; value /= 128 {
		reversed = append(reversed, 128+byte(value%128))
	}
	slices.Reverse(reversed)
	return reversed
}

func compareOID(t *testing.T, rows *strings.Builder, oid ObjectIdentifier, mode, appendMode int, n int64) {
	t.Helper()
	other := slices.Clone(oid)
	switch mode {
	case 1:
		other = append(other, 1)
	case 2:
		other[len(other)-1] = (other[len(other)-1]%40 + 1) % 40
	case 3:
		if len(other) > 2 {
			other = other[:len(other)-1]
		}
	}
	equal := oid.Equal(other)
	wantEqual := mode == 0 || mode == 3 && len(oid) == 2
	if equal != wantEqual || other.Equal(oid) != wantEqual {
		t.Fatalf("unexpected equality for %v and %v", oid, other)
	}
	dotted := oid.String()
	parts := strings.Split(dotted, ".")
	if len(parts) != len(oid) {
		t.Fatalf("oid.String() = %q, want %d arcs", dotted, len(oid))
	}
	for i, part := range parts {
		if part != strconv.Itoa(oid[i]) {
			t.Fatalf("oid.String() token %d = %q, want %d", i, part, oid[i])
		}
	}
	want := base128Spec(uint64(oid[0])*40 + uint64(oid[1]))
	for _, arc := range oid[2:] {
		want = append(want, base128Spec(uint64(arc))...)
	}
	encoder, err := makeObjectIdentifier(oid)
	if err != nil || encoder.Len() != len(want) {
		t.Fatalf("makeObjectIdentifier(%v) = %v, %v, want length %d", oid, encoder, err, len(want))
	}
	storage := bytes.Repeat([]byte{0xfa}, len(want)+2)
	encoded := storage[1 : len(storage)-1 : len(storage)-1]
	encoder.Encode(encoded)
	if !bytes.Equal(encoded, want) || storage[0] != 0xfa || storage[len(storage)-1] != 0xfa {
		t.Fatalf("encoder output %x, want %x", storage, want)
	}
	var prefix []byte
	switch appendMode {
	case 1:
		prefix = []byte{90, 51}
	case 2:
		prefix = make([]byte, 2, 12)
		copy(prefix, []byte{90, 51})
	}
	wantAppend := append(slices.Clone(prefix), base128Spec(uint64(n))...)
	appended := appendBase128Int(prefix, n)
	if !bytes.Equal(appended, wantAppend) ||
		(appendMode != 0 && (&appended[0] == &prefix[0]) != (appendMode == 2)) {
		t.Fatalf("appendBase128Int(%x, %d) = %x, want %x and expected reuse", prefix, n, appended, wantAppend)
	}
	equalFlag := 0
	if equal {
		equalFlag = 1
	}
	fmt.Fprintf(rows, "%d %d %d", mode, appendMode, n)
	for _, arc := range oid {
		fmt.Fprintf(rows, " %d", arc)
	}
	fmt.Fprintf(rows, "|%d:%s:%d:%x:%x\n", equalFlag, dotted, encoder.Len(), encoded, appended)
}

func TestGoLeanASN1OID(t *testing.T) {
	var rows strings.Builder
	boundaries := 0
	integerEdges := []int64{0, 1, 126, 127, 128, 129, math.MaxInt64}
	for bits := 14; bits <= 56; bits += 7 {
		integerEdges = append(integerEdges, 1<<bits-1, 1<<bits, 1<<bits+1)
	}
	for first := range 3 {
		secondEdges := []int{0, 1, 38, 39}
		if first == 2 {
			secondEdges = []int{0, 39, 40, 47, 48, 127, 128, 16383, 16384, math.MaxInt32 - 80}
		}
		for _, second := range secondEdges {
			for _, tail := range [][]int{nil, {0}, {127, 128, 16383, 16384, math.MaxInt32}} {
				for mode := range 4 {
					for appendMode := range 3 {
						oid := append(ObjectIdentifier{first, second}, tail...)
						compareOID(t, &rows, oid, mode, appendMode, integerEdges[boundaries%len(integerEdges)])
						boundaries++
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			oid := make(ObjectIdentifier, 2+rng.IntN(7))
			oid[0] = rng.IntN(3)
			oid[1] = rng.IntN(40)
			if oid[0] == 2 {
				oid[1] = rng.IntN(math.MaxInt32 - 79)
			}
			for i := 2; i < len(oid); i++ {
				oid[i] = int(rng.Uint32() >> 1)
			}
			n := rng.Int64()
			if rng.IntN(2) == 0 {
				n >>= rng.IntN(63)
			}
			compareOID(t, &rows, oid, rng.IntN(4), rng.IntN(3), n)
		}
	}
	t.Logf("%d boundaries and 51,000 seeded object identifiers", boundaries)
	if err := os.WriteFile(os.Getenv("GOLEAN_ASN1_OID"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
