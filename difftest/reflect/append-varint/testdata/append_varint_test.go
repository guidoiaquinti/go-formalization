package reflect_test

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanAppendVarint(t *testing.T) {
	var rows strings.Builder
	csv := func(bytes []byte) string {
		values := make([]string, len(bytes))
		for i, b := range bytes {
			values[i] = strconv.Itoa(int(b))
		}
		return strings.Join(values, ",")
	}
	emit := func(word uintptr, backing []byte, offset, length int) {
		t.Helper()
		var encoded [binary.MaxVarintLen64]byte
		payload := encoded[:binary.PutUvarint(encoded[:], uint64(word))]
		original := slices.Clone(backing)
		expected := append(slices.Clone(original[offset:offset+length]), payload...)
		expectedBacking := slices.Clone(original)
		copy(expectedBacking[offset+length:], payload)
		got := reflect.GoLeanAppendVarint(backing[offset:offset+length], word)
		reused := offset < len(backing) && &got[0] == &backing[offset]
		wantReused := length+len(payload) <= len(backing)-offset
		if !slices.Equal(got, expected) || !slices.Equal(backing, expectedBacking) || reused != wantReused {
			t.Fatalf("word=%d offset=%d length=%d: bytes=%v backing=%v reuse=%t; want %v %v %t", word, offset, length, got, backing, reused, expected, expectedBacking, wantReused)
		}
		fmt.Fprintf(&rows, "%d %d %d", uint64(word), offset, length)
		for _, b := range original {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintf(&rows, "|%t:%s:%s\n", reused, csv(got), csv(backing))
	}
	initial := func(size int) []byte {
		bytes := make([]byte, size)
		for i := range bytes {
			bytes[i] = byte(0xa0 + i)
		}
		return bytes
	}
	values := []uintptr{0, 1, 126, 127, 128, 129, ^uintptr(0)}
	for shift := 7; shift < strconv.IntSize; shift += 7 {
		pivot := uintptr(1) << shift
		values = append(values, pivot-1, pivot, pivot+1)
	}
	for _, word := range values {
		n := len(binary.AppendUvarint(nil, uint64(word)))
		emit(word, nil, 0, 0)
		for _, shape := range [][3]int{{0, 0, n - 1}, {0, 0, n}, {0, 0, n + 1}, {1, 2, 2 + n - 1}, {2, 3, 3 + n}, {2, 3, 5 + n}, {3, 0, 0}} {
			offset, length, capacity := shape[0], shape[1], shape[2]
			emit(word, initial(offset+capacity), offset, length)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			word := uintptr(rng.Uint64())
			if i%2 != 0 {
				word >>= uint(rng.IntN(strconv.IntSize))
			}
			offset, length := rng.IntN(5), rng.IntN(9)
			spare := rng.IntN(13)
			if i%3 == 0 {
				spare = len(binary.AppendUvarint(nil, uint64(word)))
			}
			backing := make([]byte, offset+length+spare)
			for i := range backing {
				backing[i] = byte(rng.Uint32())
			}
			emit(word, backing, offset, length)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_APPEND_VARINT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
