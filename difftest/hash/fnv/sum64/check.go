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

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	cases := []uint64{0, 1, 1<<32 - 1, 1 << 32, 1<<63 - 1, 1 << 63, 14695981039346656037, math.MaxUint64}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, seed+1))
		for range 16667 {
			cases = append(cases, random.Uint64())
		}
	}
	var input bytes.Buffer
	for _, state := range cases {
		fmt.Fprintln(&input, state)
	}
	for i, got := range check.LeanRows("godiff-fnv-sum64", len(cases), &input) {
		state := cases[i]
		if want := fmt.Sprintf("%d %d", state, state); got != want {
			log.Fatalf("Lean state %#x: got %q, want %q", state, got, want)
		}
	}
	variants := []struct {
		name  string
		hash  hash.Hash64
		magic string
	}{
		{"sum64", fnv.New64(), "fnv\x03"},
		{"sum64a", fnv.New64a(), "fnv\x04"},
	}
	for _, variant := range variants {
		var fixture [12]byte
		copy(fixture[:], variant.magic)
		decoder := variant.hash.(encoding.BinaryUnmarshaler)
		for _, state := range cases {
			binary.BigEndian.PutUint64(fixture[4:], state)
			if err := decoder.UnmarshalBinary(fixture[:]); err != nil {
				log.Fatalf("%s initialize %#x: %v", variant.name, state, err)
			}
			for range 2 {
				if got := variant.hash.Sum64(); got != state {
					log.Fatalf("%s.Sum64 from %#x: got %#x", variant.name, state, got)
				}
			}
			if digest := variant.hash.Sum(nil); !bytes.Equal(digest, fixture[4:]) {
				log.Fatalf("%s.Sum64 altered the state %#x: digest %x", variant.name, state, digest)
			}
		}
	}
	fmt.Printf("Matched %d accumulator states across both FNV Sum64 variants\n", len(cases))
}
