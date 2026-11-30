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
	Tag, Kind, Second, Results int
	Want                       string
}

func flags(bits int) string {
	out := make([]string, 8)
	for i := range out {
		out[i] = fmt.Sprint(bits&(1<<i) != 0)
	}
	return strings.Join(out, "|")
}

func main() {
	cases := []fixture{
		{0, 0, 0, 0, "-|-|-|-|-|-|-|false"},
		{1, 0, 0, 0, flags(1)}, {2, 0, 0, 0, flags(2)}, {3, 0, 0, 0, flags(4)},
		{4, 0, 0, 0, flags(0)}, {5, 0, 0, 0, flags(0)}, {6, 0, 0, 0, flags(0)},
		{7, 0, 0, 0, flags(0)}, {8, 0, 0, 0, flags(32)},
		{9, 0, 0, 0, flags(9)}, {9, 0, 1, 0, flags(8)},
		{10, 0, 0, 0, flags(16)}, {10, 0, 0, 3, flags(16)}, {10, 0, 0, 4, flags(17)},
		{11, 0, 0, 0, flags(128)}, {12, 0, 0, 0, flags(128)},
		{13, 17, 0, 0, flags(64)}, {13, 18, 0, 0, flags(64)}, {13, 27, 0, 0, flags(0)},
		{13, 29, 0, 0, flags(128)},
	}
	f, err := os.CreateTemp("", "golean-review-type-properties-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, c.Tag, c.Kind, c.Second, c.Results)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_TYPE_PROPERTIES", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanCompilerTypeProperties",
		"difftest/cmd/compile/internal/types/properties/testdata/properties_test.go"))
	var mismatches [8]int
	for i, got := range check.LeanRows("godiff-compiler-type-properties", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		c := cases[i]
		if c.Tag == 0 {
			continue
		}
		fields := strings.Split(got, "|")
		mutants := [8]bool{
			c.Tag == 1 || c.Tag == 4 || c.Tag == 9 || c.Tag == 10 && c.Results != 0,
			c.Tag == 2 || c.Tag == 5,
			c.Tag == 3 || c.Tag == 6,
			c.Tag == 9 || c.Tag == 10,
			c.Tag == 10 && c.Results != 0,
			c.Tag == 7 || c.Tag == 8,
			c.Tag == 13 && c.Kind == 17,
			c.Tag == 13 && c.Kind == 29,
		}
		for j, field := range fields {
			if field != fmt.Sprint(mutants[j]) {
				mismatches[j]++
			}
		}
	}
	if want := [8]int{3, 1, 1, 3, 1, 1, 1, 2}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
