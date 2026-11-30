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
	Operation, Form, Negative, Exp, XPrec, XMode, ZPrec, ZMode, Alias int
	Significand, Want                                                 string
}
type literal struct {
	fixture
	altered string
}

func main() {
	cases := []literal{
		{fixture{0, 1, 0, 0, 64, 2, 2, 3, 0, "2", "1/1:false:2:2"}, "3/2:false:2:3"},
		{fixture{0, 1, 0, 0, 64, 3, 2, 2, 0, "2", "3/2:false:2:3"}, "1/1:false:2:2"},
		{fixture{0, 1, 0, 0, 2, 3, 0, 0, 1, "2", "3/2:false:2:3"}, "1/1:false:2:3"},
		{fixture{0, 1, 0, -3, 12, 2, 2, 5, 0, "1", "1/4:false:2:2"}, "3/8:false:2:5"},
		{fixture{0, 0, 1, 0, 73, 3, 0, 5, 0, "0", "0:true:73:5"}, "0:false:73:3"},
		{fixture{0, 0, 1, 0, 73, 3, 2, 5, 1, "0", "0:true:73:3"}, "0:false:2:5"},
		{fixture{0, 2, 0, 0, 41, 2, 0, 5, 0, "0", "inf:false:41:5"}, "inf:false:41:2"},
		{fixture{0, 2, 1, 0, 41, 2, 0, 5, 0, "0", "square root of negative operand"}, "inf:true:41:5"},
		{fixture{0, 1, 1, 0, 41, 2, 0, 5, 0, "2", "square root of negative operand"}, "0:false:41:5"},
		{fixture{1, 1, 0, -6, 53, 0, 21, 2, 0, "25", "5/8:false:21:2"}, "1310719/2097152:false:21:2"},
		{fixture{1, 1, 0, -6, 53, 0, 22, 2, 0, "25", "2621439/4194304:false:22:2"}, "5/8:false:22:2"},
		{fixture{1, 1, 0, -6, 53, 0, 21, 5, 0, "25", "1310721/2097152:false:21:5"}, "5/8:false:21:5"},
		{fixture{1, 1, 0, -6, 53, 0, 22, 5, 0, "25", "5/8:false:22:5"}, "2621441/4194304:false:22:5"},
		{fixture{1, 1, 0, -6, 22, 2, 0, 0, 1, "25", "2621439/4194304:false:22:2"}, "5/8:false:22:2"},
	}
	f, err := os.CreateTemp("", "go-lean-float-sqrt-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, c.Operation, c.Form, c.Negative, c.Significand, c.Exp, c.XPrec, c.XMode, c.ZPrec, c.ZMode, c.Alias)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-math-big-float-sqrt", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_BIG_FLOAT_SQRT", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatSqrt", "difftest/math/big/float-sqrt/testdata/sqrt_test.go"))
	fmt.Printf("passed %d literal square roots and rejected %d altered results\n", len(cases), len(cases))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
