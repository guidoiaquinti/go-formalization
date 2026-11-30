package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/math/rand/v2/runtime-source/overlay"
)

type fixture struct {
	Seed  [4]uint64
	Count int
	Want  string
}

func main() {
	file, err := os.CreateTemp("", "golean-rand-runtime-source-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprintln(&input, c.Seed[0], c.Seed[1], c.Seed[2], c.Seed[3], c.Count)
		}
		for i, modeled := range check.LeanRows("godiff-rand-v2-runtime-source", len(cases), &input) {
			cases[i].Want = modeled
			must(encoder.Encode(cases[i]))
		}
		fmt.Printf("%s: %d Lean runtime stream rows\n", label, len(cases))
	}
	var fixed []fixture
	for _, seed := range [][4]uint64{{}, {1, 2, 3, 4}, {^uint64(0), 0, 0, ^uint64(0)},
		{1 << 63, 1 << 32, 1 << 16, 1}, {0x0102030405060708, 0, 0, 27}} {
		for _, count := range []int{0, 1, 31, 32, 33, 63, 64, 95, 96, 123, 124, 125, 129, 248, 249} {
			fixed = append(fixed, fixture{Seed: seed, Count: count})
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				cases[i].Seed = [4]uint64{rng.Uint64(), rng.Uint64(), rng.Uint64(), rng.Uint64()}
				cases[i].Count = 1 + rng.Intn(9)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_RAND_RUNTIME_SOURCE", file.Name()))
	must(overlay.Replay())
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
