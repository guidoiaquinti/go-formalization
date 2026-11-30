package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct{ A, B, Want string }

func main() {
	if strconv.IntSize != 64 {
		log.Fatal("literal controls require 64-bit words")
	}
	cases := []struct {
		fixture
		altered string
	}{
		{fixture{"170141183460469231731687303715884105728", "170141183460469231731687303715884105728", "0|1|0|0|false"}, "1|0|0|1|true"},
		{fixture{"170141183460469231731687303715884105729", "170141183460469231731687303715884105728", "0|1|0|0|false"}, "1|0|0|1|true"},
		{fixture{"170141183460469231750134047789593657344", "170141183460469231731687303715884105728", "0|1|1|1|false"}, "1|0|0|1|true"},
		{fixture{"340282366920938463463374607431768211456", "340282366920938463463374607431768211455", "0|1|1|1|false"}, "0|1|0|0|false"},
		{fixture{"340282366920938463463374607431768211457", "18446744073709551617", "0|1|0|0|false"}, "1|0|0|1|true"},
		{fixture{"6277101735386680763835789423207666416102355444464034512896", "18446744073709551617", "0|1|0|0|false"}, "1|0|0|1|true"},
		{fixture{"276479423123262501578979848098200682496", "170141183460469231740910675752738881536", "2|3|3|5|true"}, "3|13|5|8|false"},
		{fixture{"36893488147419103233", "18446744073709551617", "1|0|0|1|true"}, "1|0|0|1|false"},
		{fixture{"46116860184273879041", "18446744073709551739", "1|2|2|5|true"}, "0|1|1|2|false"},
	}
	f, err := os.CreateTemp("", "go-lean-lehmer-simulate-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, 64, c.A, c.B)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-math-big-lehmer-simulate", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("literal %d: Lean %q, want %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_BIG_LEHMER_SIMULATE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanLehmerSimulate", "difftest/math/big/lehmer-simulate/testdata/simulate_test.go"))
	fmt.Printf("passed %d literal simulation observations and rejected %d altered results\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
