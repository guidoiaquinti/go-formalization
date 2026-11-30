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
	Tag, Merge, Strict, Reg int
	Fields                  []int
	Want                    string
}

func main() {
	f, err := os.CreateTemp("", "golean-compare-cost-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, r := range rows {
			fmt.Fprint(&input, r.Tag, " ", r.Merge, " ", r.Strict, " ", r.Reg)
			for _, field := range r.Fields {
				fmt.Fprint(&input, " ", field)
			}
			fmt.Fprintln(&input)
		}
		for i, want := range check.LeanRows("godiff-compiler-compare-cost", len(rows), &input) {
			r := rows[i]
			r.Want = want
			must(enc.Encode(r))
		}
		fmt.Printf("compare cost %s: %d rows\n", label, len(rows))
	}
	var fixed []fixture
	for tag := range 9 {
		for merge := range 2 {
			for strict := range 2 {
				for _, reg := range []int{4, 8} {
					fixed = append(fixed, fixture{tag, merge, strict, reg, nil, ""})
					for a := range 18 {
						for _, b := range []int{0, 1, 2, 4, 6, 12, 16} {
							fixed = append(fixed, fixture{tag, merge, strict, reg, []int{a, b, 0}, ""})
						}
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
			fields := make([]int, rng.Intn(8))
			for j := range fields {
				fields[j] = rng.Intn(18)
			}
			rows[i] = fixture{rng.Intn(9), rng.Intn(2), rng.Intn(2), 4 * (1 + rng.Intn(2)), fields, ""}
		}
		compare(fmt.Sprint(seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPARE_COST", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/compare", "TestGoLeanComparisonCost", "difftest/cmd/compile/compare-cost/testdata/cost_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
