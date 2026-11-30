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
)

type field struct{ Name, Package int }
type fixture struct {
	Live, FieldPresent, TagPresent, Index, Stop int
	Fields                                      []field
	Tags                                        []int
	Want                                        string
}

func main() {
	f, err := os.CreateTemp("", "golean-aggregate-types-")
	must(err)
	defer os.Remove(f.Name())
	out := bufio.NewWriter(f)
	enc := gob.NewEncoder(out)
	var fixed []fixture
	for a := range 8 {
		for b := range 8 {
			for path := range 4 {
				for _, index := range []int{-2, 0, 1, 2, 5} {
					for _, tags := range [][]int{nil, {}, {1}, {0, 2}, {1, 2, 0}} {
						fields := []field{{a, 2}, {b, path}}
						fixed = append(fixed, fixture{1, 1, 1, index, index + 2, fields, tags, ""})
					}
				}
			}
		}
	}
	for live := range 2 {
		for f := range 2 {
			for t := range 2 {
				fixed = append(fixed, fixture{live, f, t, -1, 0, nil, nil, ""}, fixture{live, f, t, 0, 1, nil, []int{1}, ""})
			}
		}
	}
	compare("fixed", fixed, enc)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				fields := make([]field, rng.Intn(10))
				for j := range fields {
					fields[j] = field{rng.Intn(8), rng.Intn(4)}
				}
				tags := make([]int, rng.Intn(11))
				for j := range tags {
					tags[j] = rng.Intn(3)
				}
				rows[i] = fixture{rng.Intn(2), rng.Intn(2), rng.Intn(2), rng.Intn(14) - 2, rng.Intn(9), fields, tags, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows, enc)
		}
	}
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_AGGREGATE_TYPES", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanAggregateTypes", "difftest/go/types/aggregate-types/testdata/aggregate_test.go"))
}

func compare(label string, rows []fixture, enc *gob.Encoder) {
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprint(&input, r.Live, " ", r.FieldPresent, " ", r.TagPresent, " ", r.Index, " ", r.Stop, " ", len(r.Fields))
		for _, m := range r.Fields {
			fmt.Fprint(&input, " ", m.Name, " ", m.Package)
		}
		for _, t := range r.Tags {
			fmt.Fprint(&input, " ", t)
		}
		fmt.Fprintln(&input)
	}
	for i, want := range check.LeanRows("godiff-go-types-aggregate-types", len(rows), &input) {
		r := rows[i]
		r.Want = want
		must(enc.Encode(r))
	}
	fmt.Printf("aggregate types %s: %d Lean rows\n", label, len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
