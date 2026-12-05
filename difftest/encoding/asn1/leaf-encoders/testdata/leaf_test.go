package asn1

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func compareLeafEncoder(t *testing.T, rows *strings.Builder, kind, extra, flag int, data []byte) {
	t.Helper()
	var value encoder
	var want []byte
	switch kind {
	case 0:
		value, want = byteEncoder(flag), []byte{byte(flag)}
	case 1:
		value, want = bytesEncoder(data), data
	case 2:
		value, want = stringEncoder(string(data)), data
	case 3:
		value = bitStringEncoder(BitString{Bytes: data, BitLength: len(data)*8 - flag})
		want = append([]byte{byte(flag)}, data...)
	}
	length := value.Len()
	if length != len(want) {
		t.Fatalf("kind %d: Len()=%d, want %d", kind, length, len(want))
	}
	backing := bytes.Repeat([]byte{0xfa}, length+extra+2)
	dst := backing[1 : len(backing)-1]
	value.Encode(dst)
	if !bytes.Equal(dst[:length], want) || backing[0] != 0xfa || backing[len(backing)-1] != 0xfa {
		t.Fatalf("kind %d: guarded bytes=%x, want prefix %x", kind, backing, want)
	}
	for i, b := range dst[length:] {
		if b != 0xfa {
			t.Fatalf("kind %d: spare destination byte %d changed to %02x", kind, i, b)
		}
	}
	fmt.Fprintf(rows, "%d %d %d", kind, extra, flag)
	for _, b := range data {
		fmt.Fprintf(rows, " %d", b)
	}
	fmt.Fprintf(rows, "|%d:%x\n", length, dst)
}

func TestGoLeanASN1LeafEncoders(t *testing.T) {
	bytesEncoder(nil).Encode(nil)
	stringEncoder("").Encode(nil)
	var rows strings.Builder
	var counts [4]int
	emit := func(kind, extra, flag int, content []byte) {
		compareLeafEncoder(t, &rows, kind, extra, flag, content)
		counts[kind]++
	}
	for _, extra := range []int{0, 1, 7} {
		for value := range 256 {
			emit(0, extra, value, nil)
		}
		for _, s := range []string{"", "A", "A\x00B", "é", "語", "🙂", "e\u0301", "\U0010ffff", strings.Repeat("x", 16), strings.Repeat("é", 16)} {
			emit(2, extra, 0, []byte(s))
		}
		for _, length := range []int{0, 1, 2, 7, 8, 15, 16, 32} {
			for _, pattern := range []byte{0, 0x55, 0xff} {
				data := bytes.Repeat([]byte{pattern}, length)
				emit(1, extra, 0, data)
				for padding := 0; padding < 8 && (length != 0 || padding == 0); padding++ {
					content := bytes.Clone(data)
					if padding != 0 {
						content[length-1] &= 0xff << padding
					}
					emit(3, extra, padding, content)
				}
			}
		}
	}
	t.Logf("boundary profiles in byte, bytes, string and bit-string order: %v", counts)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			data := make([]byte, rng.IntN(33))
			for i := range data {
				data[i] = byte(rng.Uint32())
			}
			emit(1, rng.IntN(8), 0, data)
			var text strings.Builder
			for range rng.IntN(13) {
				r := rune(rng.IntN(0x110000))
				if r >= 0xd800 && r <= 0xdfff {
					r = 'é'
				}
				text.WriteRune(r)
			}
			emit(2, rng.IntN(8), 0, []byte(text.String()))
			padding := 0
			if len(data) > 0 {
				padding = rng.IntN(8)
				data[len(data)-1] &= 0xff << padding
			}
			emit(3, rng.IntN(8), padding, data)
		}
	}
	t.Logf("all profiles: %v", counts)
	if err := os.WriteFile(os.Getenv("GOLEAN_ASN1_LEAF_ENCODERS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
