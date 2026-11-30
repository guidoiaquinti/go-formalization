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
	Tag, Count, Offset, Unchecked int
	Initial                       uint64
	Want                          string
}

func main() {
	f, err := os.CreateTemp("", "golean-typebits-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, r := range rows {
			fmt.Fprintln(&input, r.Tag, r.Count, r.Offset, r.Initial, r.Unchecked)
		}
		for i, want := range check.LeanRows("godiff-compiler-typebits", len(rows), &input) {
			r := rows[i]
			r.Want = want
			must(enc.Encode(r))
		}
		fmt.Printf("typebits %s: %d rows\n", label, len(rows))
	}
	var fixed []fixture
	for tag := range 15 {
		for _, count := range []int{0, 1, 2, 7, 9} {
			for _, slot := range []int{0, 1, 15, 30, 31, 32, 33} {
				for _, initial := range []uint64{0, 1, 1 << 31, 1 << 32, 1 << 63, ^uint64(0)} {
					fixed = append(fixed, fixture{Tag: tag, Count: count, Offset: slot * 8, Initial: initial})
					if tag == 0 {
						fixed = append(fixed, fixture{Tag: tag, Count: count, Offset: slot*8 + 1, Unchecked: 1, Initial: initial})
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			r := fixture{Tag: rng.Intn(15), Count: rng.Intn(10), Offset: rng.Intn(35) * 8, Initial: rng.Uint64()}
			if r.Tag == 0 && i%2 == 0 {
				r.Unchecked = 1
				r.Offset++
			}
			rows[i] = r
		}
		compare(fmt.Sprint(seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TYPEBITS_LAYOUT", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/typebits", "TestGoLeanTypeBitsLayout", "difftest/cmd/compile/typebits/testdata/layout_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
