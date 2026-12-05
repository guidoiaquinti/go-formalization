package main

import (
	"bytes"
	"encoding"
	"encoding/binary"
	"fmt"
	"hash"
	"hash/fnv"
	"log"
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	variants := []struct {
		h     hash.Hash
		width int
	}{
		{fnv.New32(), 4}, {fnv.New32a(), 4},
		{fnv.New64(), 8}, {fnv.New64a(), 8},
		{fnv.New128(), 16}, {fnv.New128a(), 16},
	}
	var input bytes.Buffer
	var expected []string
	for i, variant := range variants {
		decoder := variant.h.(encoding.BinaryUnmarshaler)
		observe := func(high, low uint64, prefix []byte) {
			var words [16]byte
			binary.BigEndian.PutUint64(words[:8], high)
			binary.BigEndian.PutUint64(words[8:], low)
			digest := words[16-variant.width:]
			fixture := append([]byte{'f', 'n', 'v', byte(i + 1)}, digest...)
			if err := decoder.UnmarshalBinary(fixture); err != nil {
				log.Fatalf("variant %d setup: %v", i, err)
			}
			want := append(bytes.Clone(prefix), fixture...)
			appended, appendErr := variant.h.(encoding.BinaryAppender).AppendBinary(prefix)
			marshaled, marshalErr := variant.h.(encoding.BinaryMarshaler).MarshalBinary()
			if appendErr != nil || marshalErr != nil || !bytes.Equal(appended, want) ||
				!bytes.Equal(marshaled, fixture) || !bytes.Equal(prefix, want[:len(prefix)]) ||
				!bytes.Equal(variant.h.Sum(nil), digest) {
				log.Fatalf("variant %d state %x: append=(%x, %v) want %x; marshal=(%x, %v) want %x",
					i, digest, appended, appendErr, want, marshaled, marshalErr, fixture)
			}
			if variant.width == 4 {
				low = uint64(uint32(low))
			}
			fmt.Fprintf(&input, "%d %d %d", i, high, low)
			for _, b := range prefix {
				fmt.Fprintf(&input, " %d", b)
			}
			input.WriteByte('\n')
			line := []byte("false")
			for _, b := range want {
				line = strconv.AppendUint(append(line, ' '), uint64(b), 10)
			}
			line = append(line, " | false"...)
			for _, b := range fixture {
				line = strconv.AppendUint(append(line, ' '), uint64(b), 10)
			}
			expected = append(expected, string(line))
		}
		for _, word := range []uint64{0, 1, 0x0102030405060708, 1 << 63, math.MaxUint64} {
			observe(word, word^0x80, nil)
		}
		for _, seed := range []uint64{17, 103, 2027} {
			random := rand.New(rand.NewPCG(seed, seed+1))
			for j := range 16667 {
				prefix := make([]byte, j%9, j%9+16*(j%2))
				for k := range prefix {
					prefix[k] = byte(random.Uint32())
				}
				observe(random.Uint64(), random.Uint64(), prefix)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-fnv-marshal", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean=%q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Matched %d FNV binary encoding cases\n", len(expected))
}
