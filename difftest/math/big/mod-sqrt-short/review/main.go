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
	Branch     int
	X, P, Want string
	Square     bool
}

func main() {
	cases := []struct {
		fixture
		altered string
	}{
		{fixture{0, "-2", "3", "1", true}, "2"},
		{fixture{0, "-11", "11", "0", true}, "11"},
		{fixture{0, "-14", "27", "4", false}, "13"},
		{fixture{0, "2", "15", "1", false}, "0"},
		{fixture{0, "-170141183460469231731687303715884105723", "170141183460469231731687303715884105727", "2", true}, "170141183460469231731687303715884105725"},
		{fixture{1, "0", "5", "0", true}, "5"},
		{fixture{1, "-1", "5", "3", true}, "2"},
		{fixture{1, "-20", "13", "12", false}, "0"},
		{fixture{1, "2", "21", "18", false}, "3"},
		{fixture{1, "-312", "29", "23", true}, "6"},
		{fixture{1, "-3", "13", "7", true}, "6"},
		{fixture{1, "-1569275433846670190958947355801916604025588861116008628231", "340282366920938463463374607431768211461", "303486542753793683297074286749985423170", false}, "0"},
	}
	f, err := os.CreateTemp("", "go-lean-short-sqrt-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, c.Branch, c.X, c.P)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-math-big-mod-sqrt-short", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_BIG_MOD_SQRT_SHORT", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanModSqrtShort", "difftest/math/big/mod-sqrt-short/testdata/sqrt_test.go"))
	fmt.Printf("passed %d literal modular roots and rejected %d altered results\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
