package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Operation  int
	A, B, Want string
}

func main() {
	cases := []struct {
		fixture
		altered string
	}{
		{fixture{0, "0", "0", "0|0|0"}, "0|1|0"},
		{fixture{0, "0", "-42", "42|0|-1"}, "42|0|1"},
		{fixture{0, "-42", "0", "42|-1|0"}, "42|1|0"},
		{fixture{1, "-81", "81", "81|0|1"}, "81|-1|0"},
		{fixture{1, "13", "65", "13|1|0"}, "13|-4|1"},
		{fixture{1, "65", "-13", "13|0|-1"}, "13|1|4"},
		{fixture{1, "3138550867693340381917894711603833208051177722232017256671", "-340282366920938463463374607431768211511", "1|88864046451795759331849538635777056067|819626161125256865712750332046582917448118928918557828996"}, "1|0|0"},
	}
	// Cassini's identity supplies the coefficients independently of Euclidean division.
	f0, f1 := big.NewInt(0), big.NewInt(1)
	for range 1039 {
		f0, f1 = f1, new(big.Int).Add(f0, f1)
	}
	f2 := new(big.Int).Add(f0, f1)
	f3 := new(big.Int).Add(f1, f2)
	scaled := func(n *big.Int) string { return new(big.Int).Mul(n, big.NewInt(39)).String() }
	for _, operation := range []int{0, 1} {
		cases = append(cases, struct {
			fixture
			altered string
		}{
			fixture{operation, "-" + scaled(f2), scaled(f3), "39|" + f1.String() + "|" + f0.String()},
			"39|" + f3.String() + "|" + f2.String()})
	}
	f, err := os.CreateTemp("", "go-lean-gcd-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, c.Operation, c.A, c.B)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-math-big-gcd", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("literal %d: Lean %q, want %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_BIG_GCD", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanGCD", "difftest/math/big/gcd/testdata/gcd_test.go"))
	fmt.Printf("passed %d literal GCD observations and rejected %d altered results\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
