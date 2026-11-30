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
	Text, Want            string
	Base, Precision, Mode int
}
type literal struct {
	fixture
	altered string
}

func main() {
	cases := []literal{
		{fixture{"", "0|EOF||-", 0, 53, 0}, "10|number has no digits||-"},
		{fixture{"0x!", "16|number has no digits|33|-", 0, 53, 0}, "10|number has no digits|33|-"},
		{fixture{"+.", "10|number has no digits||-", 0, 53, 0}, "10||0|0"},
		{fixture{"1e+_2?", "10|'_' must separate successive digits|63|-", 0, 53, 0}, "10|number has no digits|63|-"},
		{fixture{"0b12!", "2||50,33|1/1:false:53:0:0", 0, 53, 0}, "2||33|1/1:false:53:0:0"},
		{fixture{"0x1.8p+1rest", "16||114,101,115,116|3/1:false:3:0:0", 0, 3, 0}, "10||114,101,115,116|3/1:false:3:0:0"},
		{fixture{"0b111 ", "2||32|8/1:false:2:0:1", 0, 2, 0}, "2||32|6/1:false:2:0:-1"},
		{fixture{"-0b111 ", "2||32|6/1:true:2:2:1", 0, 2, 2}, "2||32|8/1:true:2:2:-1"},
		{fixture{"0x1", "16||120,49|0:false:64:0:0", 16, 0, 0}, "16|||1/1:false:64:0:0"},
		{fixture{"-0x0p2147483647!", "16||33|0:true:64:0:0", 0, 0, 0}, "16|exponent overflow|33|-"},
		{fixture{"1p2147483647!", "10|exponent overflow|33|-", 0, 53, 0}, "10|exponent overflow||-"},
		{fixture{"1p-2147483650!", "10|exponent overflow|33|-", 0, 53, 0}, "10|exponent has no digits|33|-"},
		{fixture{"1p+?", "10|number has no digits|63|-", 0, 53, 0}, "10|exponent has no digits||-"},
	}
	f, err := os.CreateTemp("", "go-lean-float-scan-internal-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprint(&input, c.Base, " ", c.Precision, " ", c.Mode)
		for _, b := range []byte(c.Text) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-math-big-float-scan-internal", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_BIG_FLOAT_SCAN_INTERNAL", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatScanInternal", "difftest/math/big/float-scan-internal/testdata/scan_test.go"))
	fmt.Printf("passed %d literal scans and rejected %d altered results\n", len(cases), len(cases))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
