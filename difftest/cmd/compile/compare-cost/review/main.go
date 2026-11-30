package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Tag, Merge, Strict, Reg int
	Fields                  []int
	Want                    string
}

func main() {
	rows := []fixture{
		{0, 1, 0, 8, []int{0}, "true|false,false|1|1|1,1:1,1,1"},
		{7, 0, 0, 8, []int{7}, "false|true,false|4|0|16,1:2,16,1"},
		{8, 0, 0, 8, nil, "true|true,false|0|0|"},
		{2, 0, 0, 8, []int{0, 0, 0}, "false|false,false|2|3|3,3:1,1,1/2,3:1,1,2/1,3:1,1,3"},
		{1, 1, 0, 4, []int{0, 2}, "true|false,false|2|3|1,1:1,1,1/8,2:2,8,2"},
		{0, 1, 0, 8, []int{0, 0, 0}, "true|false,false|1|1|3,3:1,3,3/2,3:1,2,3/1,3:1,1,3"},
		{0, 1, 1, 8, []int{0, 0, 0}, "true|false,false|1|3|1,1:1,1,1/1,2:1,1,2/1,3:1,1,3"},
	}
	f, err := os.CreateTemp("", "golean-compare-cost-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c))
		fmt.Fprint(&input, c.Tag, " ", c.Merge, " ", c.Strict, " ", c.Reg)
		for _, code := range c.Fields {
			fmt.Fprint(&input, " ", code)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	got := check.LeanRows("godiff-compiler-compare-cost", len(rows), &input)
	for i, observation := range got {
		if observation != rows[i].Want {
			log.Fatalf("row %d: got %q expected %q", i, observation, rows[i].Want)
		}
	}
	get := func(row, field int) string { return strings.Split(got[row], "|")[field] }
	clearRun, strictRun := strings.Split(get(4, 4), "/")[0], strings.Split(get(6, 4), "/")[0]
	mergedField := strings.Split(get(5, 4), "/")[0]
	mutants := []struct{ result, wrong string }{
		{get(2, 0), "false"},                          // inherit the element's algorithm for a zero-length array
		{get(1, 1), "true,true"},                      // include blank fields in the interface check
		{get(4, 2), "1"},                              // ignore the synthetic four-byte register
		{strings.Split(clearRun, ":")[0], "16,2"},     // merge across field padding
		{strings.Split(mergedField, ":")[1], "1,1,1"}, // ignore load merging
		{get(1, 3), "2"},                              // accumulate the blank field's cost
		{strings.Split(strictRun, ":")[0], "3,3"},     // ignore strict alignment
	}
	for i, m := range mutants {
		if m.result == m.wrong {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_COMPARE_COST", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/compare", "TestGoLeanComparisonCost", "difftest/cmd/compile/compare-cost/testdata/cost_test.go"))
	fmt.Printf("compiler comparison review: %d Go/Lean rows, %d mutants rejected\n", len(rows), len(mutants))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
