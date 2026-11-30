package main

import (
	"fmt"
	"math/rand"
	"slices"

	"github.com/guidoiaquinti/go-formalization/difftest/strconv/byte-search/fixture"
)

func main() {
	makeCase := func(input []byte, key byte) fixture.Case {
		return fixture.Case{Input: input, Key: key, Index: slices.Index(input, key)}
	}
	var cases []fixture.Case
	for n := range 256 {
		b := byte(n)
		cases = append(cases, makeCase(nil, b), makeCase([]byte{b}, b), makeCase([]byte{^b}, b))
	}
	for _, size := range []int{15, 16, 17, 31, 32, 33, 63, 64, 65, 127, 128, 129, 255, 256, 257} {
		for _, position := range []int{0, size / 2, size - 1} {
			input := make([]byte, size)
			input[position] = 255
			input[size-1] = 255
			cases = append(cases, makeCase(input, 255), makeCase(input, 128))
		}
	}
	fixture.Compare(cases)
	fmt.Printf("strconv byte search: %d boundary rows match Lean\n", len(cases))
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		sample := make([]fixture.Case, 20000)
		for i := range sample {
			input := make([]byte, rng.Intn(321))
			rng.Read(input)
			key := byte(rng.Uint32())
			if i%2 == 0 && len(input) > 0 {
				input[rng.Intn(len(input))] = key
			}
			sample[i] = makeCase(input, key)
		}
		fixture.Compare(sample)
		cases = append(cases, sample...)
		fmt.Printf("strconv byte search seed %d: %d rows match Lean\n", seed, len(sample))
	}
	fixture.CompareNative(cases)
}
