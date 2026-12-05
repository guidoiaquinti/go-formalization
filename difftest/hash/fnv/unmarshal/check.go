package main

import (
	"bytes"
	"encoding"
	"fmt"
	"hash"
	"hash/fnv"
	"log"
	"math/big"
	"math/rand/v2"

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
		h := variant.h
		unmarshal := h.(encoding.BinaryUnmarshaler)
		marker := []byte{'f', 'n', 'v', byte(i + 1)}
		size := len(marker) + variant.width
		observe := func(data []byte) {
			old := h.Sum(nil)
			code, message, want := 0, "", old
			switch {
			case !bytes.HasPrefix(data, marker):
				code, message = 1, "hash/fnv: invalid hash state identifier"
			case len(data) != size:
				code, message = 2, "hash/fnv: invalid hash state size"
			default:
				want = data[len(marker):]
			}
			err := unmarshal.UnmarshalBinary(data)
			got := h.Sum(nil)
			if (err != nil) != (code != 0) || (err != nil && err.Error() != message) || !bytes.Equal(got, want) {
				log.Fatalf("variant %d input %x previous state %x: got (%x, %v), want (%x, %q)", i, data, old, got, err, want, message)
			}
			var word big.Int
			fmt.Fprintf(&input, "%d %s", i, word.SetBytes(old).String())
			for _, b := range data {
				fmt.Fprintf(&input, " %d", b)
			}
			input.WriteByte('\n')
			expected = append(expected, fmt.Sprintf("%d %s", code, word.SetBytes(want).String()))
		}
		observe(nil)
		for n := 0; n <= size+1; n++ {
			data := make([]byte, n)
			copy(data, marker)
			observe(data)
			if n >= len(marker) {
				data[3] ^= 0x80
				observe(data)
			}
		}
		for _, seed := range []uint64{17, 103, 2027} {
			random := rand.New(rand.NewPCG(seed, seed+1))
			for j := range 16667 {
				n := size
				if j%4 >= 2 {
					n = random.IntN(size + 5)
				}
				data := make([]byte, n)
				for k := range data {
					data[k] = byte(random.Uint32())
				}
				copy(data, marker)
				if j%2 != 0 && n >= len(marker) {
					data[random.IntN(len(marker))] ^= 0x80
				}
				observe(data)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-fnv-unmarshal", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean=%q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Matched %d FNV UnmarshalBinary cases\n", len(expected))
}
