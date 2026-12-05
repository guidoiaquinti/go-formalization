package asn1

import (
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func compareBitString(t *testing.T, rows *strings.Builder, content []byte, index int) {
	t.Helper()
	payload := content[1:]
	padding := int(content[0])
	length := len(payload)*8 - padding
	parsed, err := parseBitString(content)
	if err != nil || parsed.BitLength != length || !bytes.Equal(parsed.Bytes, payload) ||
		parsed.Bytes == nil || (len(payload) != 0 && &parsed.Bytes[0] != &payload[0]) {
		t.Fatalf("parseBitString(%x) = %+v, %v", content, parsed, err)
	}

	var expected int
	expectedAligned := make([]byte, len(payload))
	for i := range length {
		value := (payload[i/8] >> (7 - i%8)) & 1
		if i == index {
			expected = int(value)
		}
		offset := padding + i
		expectedAligned[offset/8] |= value << (7 - offset%8)
	}
	bit := parsed.At(index)
	aligned := parsed.RightAlign()
	shared := len(payload) == 0 && aligned != nil ||
		len(payload) != 0 && len(aligned) == len(payload) && &aligned[0] == &payload[0]
	if bit != expected || !bytes.Equal(aligned, expectedAligned) || shared != (padding == 0) {
		t.Fatalf("content=%x index=%d: bit=%d want %d, aligned=%x want %x, shared=%t",
			content, index, bit, expected, aligned, expectedAligned, shared)
	}

	fmt.Fprint(rows, index)
	for _, b := range content {
		fmt.Fprintf(rows, " %d", b)
	}
	reuse := 0
	if shared {
		reuse = 1
	}
	fmt.Fprintf(rows, "|%d:%x:%d:%x:%d\n", parsed.BitLength, parsed.Bytes, bit, aligned, reuse)
}

func TestGoLeanASN1BitString(t *testing.T) {
	if value := (BitString{}).RightAlign(); value != nil {
		t.Fatalf("zero value RightAlign() = %#v", value)
	}
	var rows strings.Builder
	boundaries := 0
	for _, count := range []int{0, 1, 2, 7, 8, 9, 16, 31, 32} {
		for padding := 0; padding < 8 && (count != 0 || padding == 0); padding++ {
			for _, pattern := range []byte{0, 0x55, 0xff} {
				content := make([]byte, count+1)
				content[0] = byte(padding)
				for i := 1; i <= count; i++ {
					content[i] = pattern ^ (byte(i-1) * 17)
				}
				if padding != 0 {
					content[count] &= 0xff << padding
				}
				length := count*8 - padding
				for _, index := range []int{math.MinInt, -1, 0, 1, 7, 8, length - 1, length} {
					compareBitString(t, &rows, content, index)
					boundaries++
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			count := rng.IntN(33)
			content := make([]byte, count+1)
			padding := 0
			if count != 0 {
				padding = rng.IntN(8)
				content[0] = byte(padding)
				for i := 1; i <= count; i++ {
					content[i] = byte(rng.Uint32())
				}
				content[count] &= 0xff << padding
			}
			length := count*8 - padding
			compareBitString(t, &rows, content, rng.IntN(length+5)-2)
		}
	}
	t.Logf("%d boundaries and 51,000 seeded well-formed content profiles", boundaries)
	if err := os.WriteFile(os.Getenv("GOLEAN_ASN1_BIT_STRING"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
