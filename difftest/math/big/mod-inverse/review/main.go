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
	Operation           int
	Base, Modulus, Want string
}

func main() {
	cases := []struct {
		fixture
		altered string
	}{
		{fixture{0, "-2", "-5", "2"}, "3"},
		{fixture{0, "-1569275433846670190958947355801916604025588861116008628455", "170141183460469231731687303715884105727", "166541340952867733195784046765083489155"}, "3599842507605460535909256945009966572"},
		{fixture{0, "0", "1", "0"}, "no inverse"},
		{fixture{0, "1", "0", "1"}, "divide by zero"},
		{fixture{0, "2", "0", "no inverse"}, "divide by zero"},
		{fixture{0, "-1", "0", "divide by zero"}, "no inverse"},
		{fixture{0, "6", "15", "no inverse"}, "nil pointer"},
		{fixture{1, "6", "15", "no inverse"}, "nil pointer"},
		{fixture{1, "7", "19", "nil pointer"}, "11"},
		{fixture{1, "-1", "0", "divide by zero"}, "nil pointer"},
		{fixture{2, "7", "19", "11"}, "2"},
		{fixture{2, "6", "15", "nil pointer"}, "no inverse"},
		{fixture{2, "1", "0", "1"}, "divide by zero"},
		{fixture{2, "0", "0", "nil pointer"}, "divide by zero"},
	}
	f, err := os.CreateTemp("", "go-lean-mod-inverse-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, c.Operation, c.Base, c.Modulus)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-math-big-mod-inverse", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("literal %d: Lean %q, want %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_BIG_MOD_INVERSE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanModInverse", "difftest/math/big/mod-inverse/testdata/mod_inverse_test.go"))
	fmt.Printf("passed %d literal inverse observations and rejected %d altered results\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
