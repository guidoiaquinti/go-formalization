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
	Operation                     int
	Base, Exponent, Modulus, Want string
}

func main() {
	const exponent = "340282366920938463481821351505477763089"
	const extendedBase = "6277101735386680763835789423207666416102355444464034513019"
	cases := []struct {
		fixture
		altered string
	}{
		{fixture{0, "0", "0", "0", "1"}, "0"},
		{fixture{0, "0", "0", "1", "0"}, "1"},
		{fixture{0, "411", "1", "257", "154"}, "411"},
		{fixture{0, "100", "3", "0", "1000000"}, "100"},
		{fixture{0, "123456789", exponent, "257", "143"}, "1"},
		{fixture{0, "19", exponent, "147573952589676412928", "93937588261613114067"}, "2015274989302443987"},
		{fixture{0, "123456789", exponent, "1033017668127734890496", "732137664271226679509"}, "0"},
		{fixture{1, "0", "0", "257", "1"}, "0"},
		{fixture{1, extendedBase, exponent, "36893488147419103245", "16277509890151996714"}, "34121222768509227131"},
		{fixture{2, extendedBase, exponent, "36893488147419103244", "22113735554388012119"}, "0"},
		{fixture{2, "18446744073709551617", exponent, "14167099448608935641088", "9758327614992352804865"}, "0"},
	}
	file, err := os.CreateTemp("", "go-lean-nat-exponent-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, c.Operation, c.Base, c.Exponent, c.Modulus)
		must(enc.Encode(c.fixture))
	}
	must(file.Close())
	for i, got := range check.LeanRows("godiff-math-big-nat-exponent", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("fixture %d: Lean %q, literal %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_BIG_NAT_EXPONENT", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatExponent", "difftest/math/big/nat-exponent/testdata/nat_exponent_test.go"))
	fmt.Printf("passed %d literal natural exponent cases and rejected %d altered results\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
