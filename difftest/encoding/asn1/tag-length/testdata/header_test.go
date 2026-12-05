package asn1

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

func lengthOctetsSpec(value int) []byte {
	var wide [8]byte
	binary.BigEndian.PutUint64(wide[:], uint64(value))
	n := max(1, (bits.Len64(uint64(value))+7)/8)
	return wide[len(wide)-n:]
}

func headerSpec(t tagAndLength) []byte {
	lead := byte(t.class * 64)
	if t.isCompound {
		lead += 32
	}
	header := []byte{lead + byte(min(t.tag, 31))}
	if t.tag >= 31 {
		n := t.tag
		groups := []byte{byte(n % 128)}
		for n /= 128; n != 0; n /= 128 {
			groups = append(groups, 128+byte(n%128))
		}
		slices.Reverse(groups)
		header = append(header, groups...)
	}
	if t.length < 128 {
		return append(header, byte(t.length))
	}
	octets := lengthOctetsSpec(t.length)
	header = append(header, 128+byte(len(octets)))
	return append(header, octets...)
}

func appendFixturePrefix(mode int) []byte {
	if mode == 0 {
		return nil
	}
	dst := []byte{90, 51}
	if mode == 2 {
		dst = slices.Grow(dst, 16)
	}
	return dst
}

func verifyHeaderAppend(t *testing.T, got, want, prefix []byte, mode int) {
	t.Helper()
	if !bytes.Equal(got, want) || (mode != 0 && (&got[0] == &prefix[0]) != (mode == 2)) {
		t.Fatalf("append got %x, want %x and expected buffer reuse", got, want)
	}
}

func compareHeaders(t *testing.T, rows *strings.Builder, value, mode int, h tagAndLength, offset int) {
	t.Helper()
	octets := lengthOctetsSpec(value)
	n := lengthLength(value)
	if n != len(octets) {
		t.Fatalf("lengthLength(%d)=%d, want %d", value, n, len(octets))
	}
	prefix := appendFixturePrefix(mode)
	gotLength := appendLength(prefix, value)
	verifyHeaderAppend(t, gotLength, append(slices.Clone(prefix), octets...), prefix, mode)
	prefix = appendFixturePrefix(mode)
	expectedHeader := headerSpec(h)
	gotHeader := appendTagAndLength(prefix, h)
	verifyHeaderAppend(t, gotHeader, append(slices.Clone(prefix), expectedHeader...), prefix, mode)

	// A prefix tests the absolute offset. The complete payload distinguishes
	// successful parsing of only the header from parsing the enclosing value.
	start := make([]byte, offset)
	for i := range start {
		start[i] = 0x55
	}
	leading := append(start, expectedHeader...)
	data := append(slices.Clone(leading), make([]byte, h.length)...)
	got, next, err := parseTagAndLength(data, offset)
	if err != nil || got != h || next != len(leading) {
		t.Fatalf("parseTagAndLength(header=%x, offset=%d)=%+v,%d,%v, want %+v,%d", expectedHeader, offset, got, next, err, h, len(leading))
	}
	compound := 0
	if got.isCompound {
		compound = 1
	}
	fmt.Fprintf(rows, "%d %d %d %d %d %d %d %d", value, mode, h.class, compound, h.tag, h.length, offset, h.length)
	for _, b := range leading {
		fmt.Fprintf(rows, " %d", b)
	}
	fmt.Fprintf(rows, "|%d:%x:%x:%d:%d:%d:%d:%d\n", n, gotLength, gotHeader, got.class, compound, got.tag, got.length, next)
}

func TestGoLeanASN1TagLength(t *testing.T) {
	var rows strings.Builder
	boundaries := 0
	integerEdges := []int{0, 1, 126, 127, 128, 255, 256, 257, 511, 512, 65535, 65536}
	for class := range 4 {
		for _, compound := range []bool{false, true} {
			for _, tag := range []int{0, 1, 16, 30, 31, 127, 128, 16384} {
				for _, length := range []int{0, 1, 126, 127, 128, 255, 256, 257} {
					compareHeaders(t, &rows, integerEdges[boundaries%len(integerEdges)], boundaries%3,
						tagAndLength{class: class, isCompound: compound, tag: tag, length: length}, boundaries%6)
					boundaries++
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			value := rng.IntN(65537)
			if rng.IntN(2) == 0 {
				value = rng.IntN(300)
			}
			compareHeaders(t, &rows, value, rng.IntN(3), tagAndLength{class: rng.IntN(4),
				isCompound: rng.IntN(2) == 1, tag: rng.IntN(1025), length: rng.IntN(300)}, rng.IntN(7))
		}
	}
	t.Logf("%d boundaries and 51,000 seeded canonical TLV headers", boundaries)
	if err := os.WriteFile(os.Getenv("GOLEAN_ASN1_TAG_LENGTH"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
