package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	V    [8]int
	Want string
}

func main() {
	cases := []fixture{
		{[8]int{3, 2, 65535, 253, 1, 256, 2, 0}, "3|2|3,1,65535,253|65535|3,2,256,253|1|3,2,65535,254|true|3,2,65535,249|0|true|true"},
		{[8]int{1, 3, 256, 162, 0, 65535, 0, 1}, "1|3|1,0,256,162|256|1,3,65535,162|2|1,3,256,160|false|1,3,256,166|0|true|true"},
	}
	f, err := os.CreateTemp("", "golean-review-mininode-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		for _, v := range c.V {
			fmt.Fprint(&input, v, " ")
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_MININODE", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanIRMiniNode",
		"difftest/cmd/compile/internal/ir/mininode/testdata/mininode_test.go"))
	var mismatches [12]int
	for i, got := range check.LeanRows("godiff-compiler-ir-mininode", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		v := cases[i].V
		before := fmt.Sprintf("%d,%d,%d,%d", v[0], v[1], v[2], v[3])
		mutants := [12]string{"0", "0", before, "0", before, fmt.Sprint(v[3]), fmt.Sprintf("%d,%d,%d,%d", v[0], v[1], v[2], v[6]),
			"false", fmt.Sprintf("%d,%d,%d,%d", v[0], v[1], v[2], 4*v[7]), "1", "false", "false"}
		for j, field := range strings.Split(got, "|") {
			if field != mutants[j] {
				mismatches[j]++
			}
		}
	}
	if want := [12]int{2, 2, 2, 2, 2, 2, 2, 1, 2, 2, 2, 2}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
