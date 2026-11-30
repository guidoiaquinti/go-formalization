package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mask, Query, Fold, Owner, Modifier, Name, Inst, Stop int
	Want                                                 string
}

func main() {
	f, err := os.CreateTemp("", "golean-named-methods-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	var wants []string
	folds := []int{0, 0, 1, 1, 2, 3}
	paths := []string{"<nil>", "alpha", "alpha", "beta", ""}
	add := func(c fixture) {
		var stored []string
		idx := -1
		for m := range 5 {
			if c.Mask&(1<<m) == 0 {
				continue
			}
			if idx < 0 && c.Query != 4 && (m == c.Query || c.Fold != 0 && folds[m] == folds[c.Query]) {
				idx = len(stored)
			}
			stored = append(stored, strconv.Itoa(m+1))
		}
		panicExpected := paths[c.Owner] != paths[c.Modifier] || c.Inst != 0
		if !panicExpected && (c.Name == 4 || c.Mask&(1<<c.Name) == 0) {
			stored = append(stored, "6")
		}
		c.Want = fmt.Sprintf("%d|%t|%s|%s", idx, panicExpected, strings.Join(stored, ","), strings.Join(stored[:min(c.Stop+1, len(stored))], ","))
		wants = append(wants, c.Want)
		must(enc.Encode(c))
		fmt.Fprintln(&input, c.Mask, c.Query, c.Fold, c.Owner, c.Modifier, c.Name, c.Inst, c.Stop)
	}
	for mask := range 32 {
		for query := range 6 {
			for fold := range 2 {
				for owner := range 5 {
					for modifier := range 5 {
						for _, stop := range []int{0, 2, 6} {
							add(fixture{Mask: mask, Query: query, Fold: fold, Owner: owner, Modifier: modifier, Name: (query + stop) % 6, Stop: stop})
						}
					}
				}
			}
		}
	}
	for query := range 6 {
		add(fixture{Mask: 31, Query: query, Fold: 1, Owner: 1, Modifier: 2, Name: query, Inst: 1, Stop: 6})
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-go-types-named-methods", len(wants), &input) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive named-method Lean receipts\n", len(wants))
	must(os.Setenv("GOLEAN_NAMED_METHODS", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanNamedMethods", "difftest/go/types/named-methods/testdata/methods_test.go"))
	checkInstances()
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

type instanceFixture struct {
	Arg  int
	Ops  [3]int
	Want string
}

func checkInstances() {
	f, err := os.CreateTemp("", "golean-named-instance-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	var wants []string
	commands := []int{0, 1, 2, -1, -2, -3, -4}
	for arg := 1; arg <= 3; arg++ {
		for _, a := range commands {
			for _, b := range commands {
				for _, c := range commands {
					row := instanceFixture{Arg: arg, Ops: [3]int{a, b, c}}
					var steps []string
					var seen [3]bool
					for _, op := range row.Ops {
						var indices []int
						if op >= 0 {
							indices = []int{op}
						} else {
							for i := range min(-op, 3) {
								indices = append(indices, i)
							}
						}
						var observations []string
						for _, i := range indices {
							parameter := []int{arg, arg + 16, 4}[i]
							observations = append(observations, fmt.Sprintf("%d:%d:%t", 11+i, parameter, i == 1))
							seen[i] = true
						}
						count := 0
						for _, yes := range seen {
							if yes {
								count++
							}
						}
						steps = append(steps, fmt.Sprintf("%s/%d/%t/%t", strings.Join(observations, ","), count, count < 3, count == 3))
					}
					row.Want = strings.Join(steps, "|")
					fmt.Fprintln(&input, -1, arg, a, b, c)
					wants = append(wants, row.Want)
					must(enc.Encode(row))
				}
			}
		}
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-go-types-named-methods", len(wants), &input) {
		if got != wants[i] {
			log.Fatalf("instance row %d: Lean %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive instantiated-method Lean traces\n", len(wants))
	must(os.Setenv("GOLEAN_NAMED_INSTANCE", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanNamedMethodInstances", "difftest/go/types/named-methods/testdata/instances_test.go"))
}
