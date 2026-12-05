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
		var fixture [20]byte
		copy(fixture[:], []byte{'f', 'n', 'v', byte(i + 1)})
		initialize := func(h hash.Hash, state []byte) {
			copy(fixture[4:], state)
			if err := h.(encoding.BinaryUnmarshaler).UnmarshalBinary(fixture[:4+variant.width]); err != nil {
				log.Fatalf("variant %d initialize %x: %v", i, state, err)
			}
		}
		var changed [16]byte
		next := changed[:variant.width]
		observe := func(state []byte) {
			initialize(variant.h, state)
			cloned, err := variant.h.(hash.Cloner).Clone()
			if err != nil || !bytes.Equal(cloned.Sum(nil), state) || !bytes.Equal(variant.h.Sum(nil), state) {
				log.Fatalf("variant %d Clone from %x: clone=%v, error=%v", i, state, cloned, err)
			}
			copy(next, state)
			next[0] ^= 0x80
			initialize(variant.h, next)
			if !bytes.Equal(cloned.Sum(nil), state) || !bytes.Equal(variant.h.Sum(nil), next) {
				log.Fatalf("variant %d: clone shares original state %x", i, state)
			}
			next[0] ^= 0xc0
			initialize(cloned, next)
			if !bytes.Equal(cloned.Sum(nil), next) {
				log.Fatalf("variant %d: clone mutation failed from %x", i, state)
			}
			next[0] ^= 0xc0
			if !bytes.Equal(variant.h.Sum(nil), next) {
				log.Fatalf("variant %d: clone mutation changed original %x", i, state)
			}
			var word big.Int
			value := word.SetBytes(state).String()
			fmt.Fprintf(&input, "%d %s\n", i, value)
			expected = append(expected, fmt.Sprintf("%s %s false", value, value))
		}
		var fixtureState [16]byte
		state := fixtureState[:variant.width]
		for _, value := range []byte{0, 1, 0x7f, 0x80, 0xfe, 0xff} {
			for j := range state {
				state[j] = value
			}
			observe(state)
		}
		for _, seed := range []uint64{17, 103, 2027} {
			random := rand.New(rand.NewPCG(seed, seed+1))
			for range 16667 {
				for j := range state {
					state[j] = byte(random.Uint32())
				}
				observe(state)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-fnv-clone", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean=%q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Matched %d FNV Clone cases\n", len(expected))
}
