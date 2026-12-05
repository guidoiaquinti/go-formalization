package base64

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanBase64Quantum(t *testing.T) {
	encodings := []*Encoding{StdEncoding, RawStdEncoding, StdEncoding.Strict(), RawStdEncoding.Strict()}
	var rows strings.Builder
	observe := func(id, offset int, src []byte) {
		dst := [3]byte{165, 165, 165}
		next, n, err := encodings[id].decodeQuantum(dst[:], src, offset)
		failure := "-"
		if err != nil {
			offset, ok := err.(CorruptInputError)
			if !ok {
				t.Fatalf("unexpected error type %T", err)
			}
			failure = strconv.FormatInt(int64(offset), 10)
		}
		fmt.Fprintf(&rows, "%d %d", id, offset)
		for _, b := range src {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintf(&rows, "|%d %d %s %d %d %d\n", next, n, failure, dst[0], dst[1], dst[2])
	}
	for i := range encodings {
		for _, input := range []string{"", "A", "AA", "AAA", "AAAA", "AA=", "AA=\r=", "AB==", "AAB=", "AA==!", ".\r\nAAAA"} {
			offset := 0
			if strings.HasPrefix(input, ".") {
				offset = 1
			}
			observe(i, offset, []byte(input))
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/=\r\n!\x00"
		for j := range 17000 {
			src := make([]byte, j%14)
			for i := range src {
				if j%3 != 0 {
					src[i] = alphabet[random.IntN(len(alphabet))]
				} else {
					src[i] = byte(random.Uint32())
				}
			}
			observe(random.IntN(len(encodings)), random.IntN(len(src)+1), src)
		}
	}
	strictDst := [3]byte{165, 165, 165}
	if next, n, err := StdEncoding.Strict().decodeQuantum(strictDst[:], []byte("AB=="), 0); next != 4 || n != 0 || err != CorruptInputError(2) || strictDst != [3]byte{0, 165, 165} {
		t.Fatalf("strict tail did not preserve partial write: got (%d,%d,%v), dst=%x", next, n, err, strictDst)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_BASE64_QUANTUM_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
