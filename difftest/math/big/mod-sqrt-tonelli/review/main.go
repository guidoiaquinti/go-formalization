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
	Operation  int
	X, P, Want string
}

func main() {
	cases := []struct {
		fixture
		altered string
	}{
		{fixture{0, "2", "0", "panic: big: invalid 2nd argument to Int.Jacobi: need odd integer but got 0"}, "no root"},
		{fixture{0, "4", "-6", "panic: big: invalid 2nd argument to Int.Jacobi: need odd integer but got -6"}, "2"},
		{fixture{0, "-34", "17", "0"}, "no root"},
		{fixture{0, "3", "17", "no root"}, "0"},
		{fixture{0, "-2", "11", "3"}, "8"},
		{fixture{0, "-3", "13", "7"}, "6"},
		{fixture{0, "-93", "97", "95"}, "2"},
		{fixture{1, "-93", "97", "95"}, "2"},
		{fixture{1, "-248", "257", "254"}, "3"},
		{fixture{1, "-65533", "65537", "2"}, "65535"},
		{fixture{1, "1", "65537", "1"}, "65536"},
	}
	f, err := os.CreateTemp("", "go-lean-tonelli-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, c.Operation, c.X, c.P)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-math-big-mod-sqrt-tonelli", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_BIG_MOD_SQRT_TONELLI", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanModSqrtTonelli", "difftest/math/big/mod-sqrt-tonelli/testdata/sqrt_test.go"))
	fmt.Printf("passed %d literal modular roots and rejected %d altered results\n", len(cases), len(cases))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
