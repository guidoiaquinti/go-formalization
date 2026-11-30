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
	Op, Tag, ImagTag, Bits int
	N                      string
	D, I, ID               int64
	Want                   string
}

func main() {
	cases := []fixture{
		{1, 3, 0, 0, "-9223372036854775808", 1, 0, 1, "large:9223372036854775808"},
		{2, 3, 0, 65, "0", 1, 0, 1, "large:36893488147419103231"},
		{2, 3, 0, 0, "-2", 1, 0, 1, "small:1"},
		{0, 6, 0, 0, "-1", 1, 0, 1, "-inf"},
		{1, 6, 0, 0, "1", 1, 0, 1, "unknown"},
		{1, 7, 5, 0, "3", 4, 5, 8, "complex:rat:-3/4;float:-5/8"},
		{1, 7, 6, 0, "3", 4, 1, 1, "unknown"},
		{3, 1, 0, 0, "1", 1, 0, 1, "bool:false"},
		{1, 1, 0, 0, "1", 1, 0, 1, "panic"},
		{4, 0, 0, 0, "0", 1, 0, 1, "panic"},
		{3, 0, 0, 0, "0", 1, 0, 1, "unknown"},
	}
	mutants := []string{"small:-9223372036854775808", "small:-1", "small:-2", "inf", "-inf",
		"complex:rat:-3/4;float:5/8", "complex:rat:-3/4;-inf", "bool:true", "bool:false", "unknown", "panic"}
	f, err := os.CreateTemp("", "golean-review-constant-unary-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, c.Op, c.Tag, c.N, c.D, c.ImagTag, c.I, c.ID, c.Bits)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_CONSTANT_UNARY", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanConstantUnary", "difftest/go/constant/unary/testdata/unary_test.go"))
	wrong := 0
	for i, got := range check.LeanRows("godiff-go-constant-unary", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		if got != mutants[i] {
			wrong++
		}
	}
	if wrong != len(cases) {
		log.Fatalf("mutation mismatches %d, want %d", wrong, len(cases))
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures reject %d mutated results\n", len(cases), wrong)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
