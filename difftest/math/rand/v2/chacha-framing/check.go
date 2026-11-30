package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Present       bool
	Cells, Prefix []byte
	Length        int
	Want          string
}

func main() {
	file, err := os.CreateTemp("", "golean-rand-v2-chacha-framing-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			present := 0
			if c.Present {
				present = 1
			}
			fmt.Fprint(&input, present, " ", len(c.Cells), " ", c.Length)
			for _, b := range c.Cells[:c.Length] {
				fmt.Fprint(&input, " ", b)
			}
			for _, b := range c.Prefix {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-rand-v2-chacha-framing", len(cases), &input) {
			cases[i].Want = got
			must(encoder.Encode(cases[i]))
		}
		fmt.Printf("%s: %d Lean framing rows\n", label, len(cases))
	}
	edges := []fixture{
		{}, {Prefix: []byte{0}},
		{Present: true}, {Present: true, Cells: []byte{0}},
	}
	for head := range 256 {
		cells := make([]byte, head+3)
		for i := range cells {
			cells[i] = byte(head + i)
		}
		edges = append(edges,
			fixture{Present: true, Cells: cells, Length: 1, Prefix: cells[:2]},
			fixture{Present: true, Cells: cells, Length: max(1, head), Prefix: cells[:1]},
			fixture{Present: true, Cells: cells, Length: head + 1, Prefix: cells[:head+1]},
			fixture{Present: true, Cells: cells, Length: head + 2, Prefix: []byte{^byte(head)}},
		)
	}
	compare("boundaries", edges)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				length := rng.Intn(270)
				cells := make([]byte, length+rng.Intn(10))
				rng.Read(cells)
				prefix := make([]byte, rng.Intn(20))
				rng.Read(prefix)
				if i%3 == 0 {
					prefix = cells[:rng.Intn(length+1)]
				}
				cases[i] = fixture{Present: true, Cells: cells, Prefix: prefix, Length: length}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CHACHA_FRAMING", file.Name()))
	must(check.TestInPackage("math/rand/v2", "TestGoLeanChaChaFraming",
		"difftest/math/rand/v2/chacha-framing/testdata/framing_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
