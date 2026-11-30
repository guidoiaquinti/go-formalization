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
	N, Precision, Mode, Prior int
	Want                      string
}

func main() {
	cases := []fixture{
		{0, 0, 5, 3, "9223372036854775808p-63:64:5:0"},
		{1, 1, 0, 1, "1p+2:1:0:-1"},
		{27, 63, 4, 1, "7450580596923828125p+0:63:4:0"},
		{28, 2, 0, 2, "2p+64:2:0:1"},
		{29, 2, 1, 3, "2p+66:2:1:-1"},
		{31, 1, 3, 0, "1p+73:1:3:1"},
		{31, 1, 2, 0, "1p+71:1:2:-1"},
		{128, 24, 0, 3, "9681479p+274:24:0:1"},
		{512, 53, 5, 2, "7990374703612375p+1136:53:5:1"},
		{1024, 128, 0, 1, "267789901880637671958495534075075055823p+2250:128:0:1"},
	}
	f, err := os.CreateTemp("", "float-pow5-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, c.N, c.Precision, c.Mode, c.Prior)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_POW5", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatPow5", "difftest/math/big/float-pow5/testdata/power_test.go"))
	rows := check.LeanRows("godiff-math-big-float-pow5", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("case %d got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row   int
		wrong string
	}{
		{0, "1p+0:1:5:0"}, {1, "1p+2:1:0:0"}, {2, "7450580596923828125p+0:63:4:-1"},
		// Exact one-time rounding gives both of these rejected results.
		{3, "2p+64:2:0:-1"}, {4, "3p+66:2:1:1"},
		{5, "1p+71:1:3:-1"}, {6, "1p+73:1:2:1"},
		{7, "9681479p+274:24:0:0"}, {9, "267789901880637671958495534075075055823p+2250:128:0:-1"},
	} {
		if rows[m.row] == m.wrong {
			log.Fatalf("case %d accepted incorrect power observation", m.row)
		}
	}
	fmt.Println("Ten pinned Go and Lean powers reject nine incorrect observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
