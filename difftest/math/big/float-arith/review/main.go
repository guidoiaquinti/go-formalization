package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type operand struct {
	Kind, Sign, Exp, Prec, Mode int
	Sig                         uint64
}
type fixture struct {
	X, Y                          operand
	Prec, Mode, Destination, Same int
	Want                          string
}

func main() {
	cases := []fixture{
		{operand{2, 0, 0, 8, 0, 0}, operand{2, 1, 0, 12, 0, 0}, 0, 0, 0, 0, "addition of infinities with opposite signs:0:false:12:0:0|:inf:false:12:0:0|:inf:true:12:0:0"},
		{operand{1, 0, 0, 8, 0, 1}, operand{1, 1, 0, 8, 0, 1}, 8, 4, 0, 0, ":0:true:8:4:0|:2/1:false:8:4:0|:1/1:true:8:4:0"},
		{operand{2, 0, 0, 8, 2, 0}, operand{2, 0, 0, 12, 3, 0}, 0, 0, 1, 0, ":inf:false:8:2:0|subtraction of infinities with equal signs:0:false:8:2:0|:inf:false:8:2:0"},
		{operand{0, 1, 0, 8, 2, 0}, operand{2, 0, 0, 11, 5, 0}, 0, 0, 2, 0, ":inf:false:11:5:0|:inf:true:11:5:0|multiplication of zero with infinity:0:false:11:5:0"},
		{operand{1, 0, 0, 8, 0, 3}, operand{1, 0, 0, 8, 0, 2}, 2, 5, 0, 0, ":6/1:false:2:5:1|:1/1:false:2:5:0|:6/1:false:2:5:0"},
		{operand{1, 0, 0, 8, 0, 3}, operand{}, 0, 0, 1, 1, ":6/1:false:8:0:0|:0:false:8:0:0|:9/1:false:8:0:0"},
		{operand{0, 0, 0, 8, 0, 0}, operand{1, 0, 0, 8, 0, 5}, 2, 5, 0, 0, ":6/1:false:2:5:1|:6/1:true:2:5:1|:0:false:2:5:0"},
	}
	f, err := os.CreateTemp("", "golean-review-float-arith-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		for _, o := range []operand{c.X, c.Y} {
			fmt.Fprint(&input, o.Kind, " ", o.Sign, " ", o.Sig, " ", o.Exp, " ", o.Prec, " ", o.Mode, " ")
		}
		fmt.Fprintln(&input, c.Prec, c.Mode, c.Destination, c.Same)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_ARITH", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatArith", "difftest/math/big/float-arith/testdata/arith_test.go"))
	var mismatches [3]int
	for i, got := range check.LeanRows("godiff-math-big-float-arith", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		fields := strings.Split(got, "|")
		mutants := [3]string{strings.TrimPrefix(strings.Replace(fields[0], ":true:", ":false:", 1), "addition of infinities with opposite signs"), fields[0], strings.TrimPrefix(fields[2], "multiplication of zero with infinity")}
		for j, field := range fields {
			if field != mutants[j] {
				mismatches[j]++
			}
		}
	}
	if want := [3]int{2, 7, 1}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
