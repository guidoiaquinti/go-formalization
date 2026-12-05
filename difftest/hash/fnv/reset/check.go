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
		makeHash func() hash.Hash
		width    int
		offset   string
	}{
		{func() hash.Hash { return fnv.New32() }, 4, "2166136261"},
		{func() hash.Hash { return fnv.New32a() }, 4, "2166136261"},
		{func() hash.Hash { return fnv.New64() }, 8, "14695981039346656037"},
		{func() hash.Hash { return fnv.New64a() }, 8, "14695981039346656037"},
		{fnv.New128, 16, "144066263297769815596495629667062367629"},
		{fnv.New128a, 16, "144066263297769815596495629667062367629"},
	}
	var input bytes.Buffer
	var expected []string
	for i, variant := range variants {
		h := variant.makeHash()
		encoded, err := h.(encoding.BinaryMarshaler).MarshalBinary()
		if err != nil || len(encoded) != len("fnv\x00")+variant.width {
			log.Fatalf("variant %d setup: encoded=%x, error=%v", i, encoded, err)
		}
		state := encoded[len(encoded)-variant.width:]
		unmarshal := h.(encoding.BinaryUnmarshaler)
		var word big.Int
		observe := func() {
			if err := unmarshal.UnmarshalBinary(encoded); err != nil || !bytes.Equal(h.Sum(nil), state) {
				log.Fatalf("variant %d: setup state %x failed: %v", i, state, err)
			}
			h.Reset()
			if got := word.SetBytes(h.Sum(nil)).String(); got != variant.offset {
				log.Fatalf("variant %d Reset from %x: got %s, want %s", i, state, got, variant.offset)
			}
			fmt.Fprintf(&input, "%d %s\n", i, word.SetBytes(state).String())
			expected = append(expected, variant.offset)
		}
		observe()
		clear(state)
		observe()
		state[len(state)-1] = 1
		observe()
		clear(state)
		state[0] = 0x80
		observe()
		for j := range state {
			state[j] = 0xff
		}
		observe()
		state[0] = 0x7f
		observe()
		for _, seed := range []uint64{17, 103, 2027} {
			rng := rand.New(rand.NewPCG(seed, seed+1))
			for range 16667 {
				for j := range state {
					state[j] = byte(rng.Uint32())
				}
				observe()
			}
		}
	}
	for i, got := range check.LeanRows("godiff-fnv-reset", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean=%q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Matched %d FNV Reset cases\n", len(expected))
}
