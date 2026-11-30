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
	Significand string
	Precision   uint
	Exponent    int
	Want        string
}

func main() {
	checkRoundTripWitness()
	// For every nonzero row x = m * 2^(e-p). The decimal candidate
	// at minimum digit count must lie within the source interval x ± 2^(e-p-1).
	// Even m includes endpoints. Odd m excludes them.
	cases := []fixture{
		{"0", 0, 0, ":0"},
		{"2", 2, 5, "2:2"},    // x=16, upper endpoint 20
		{"12", 4, 6, "5:2"},   // x=48, upper endpoint 50
		{"12", 4, 7, "1:3"},   // x=96, upper endpoint 100, decimal carry
		{"3", 2, 4, "12:2"},   // x=12, excluded lower endpoint 10
		{"3", 2, 5, "24:2"},   // x=24, excluded lower endpoint 20
		{"13", 4, 6, "52:2"},  // x=52, excluded lower endpoint 50
		{"13", 4, 7, "104:3"}, // x=104, excluded lower endpoint 100
		{"7", 3, 5, "28:2"},   // x=28, excluded upper endpoint 30
		{"7", 3, 6, "56:2"},   // x=56, excluded upper endpoint 60
		{"8", 4, 6, "3:2"},    // x=32, lower endpoint 30
		{"8", 4, 7, "6:2"},    // x=64, lower endpoint 60
		{"255", 8, 0, "996:0"},
		{"1000", 10, 0, "977:0"},
	}
	f, err := os.CreateTemp("", "round-shortest-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, c.Significand, c.Precision, c.Exponent)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ROUND_SHORTEST", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanRoundShortest", "difftest/math/big/round-shortest/testdata/shortest_test.go"))
	rows := check.LeanRows("godiff-math-big-round-shortest", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	incorrect := []string{"0:1", "16:2", "48:2", "96:2", "1:2", "2:2", "5:2", "1:3", "3:2", "6:2", "32:2", "64:2", "99:0", "976:0"}
	for i, wrong := range incorrect {
		if rows[i] == wrong {
			log.Fatalf("row %d accepted incorrect decimal %q", i, wrong)
		}
	}
	fmt.Println("Fourteen pinned Go and Lean shortest-decimal literals reject fourteen incorrect results")
}

// The symmetric source interval reaches below the true lower midpoint
// where the power-of-two mantissa crosses a binary exponent boundary.
func checkRoundTripWitness() {
	x := new(big.Float).SetPrec(4).SetInt64(32)
	formatted := x.Text('g', -1)
	reparsed, ok := new(big.Float).SetPrec(4).SetString(formatted)
	if !ok || formatted != "30" || reparsed.Cmp(new(big.Float).SetInt64(30)) != 0 || reparsed.Cmp(x) == 0 {
		log.Fatalf("unexpected shortest round-trip observation: text %q, reparsed %v, success %t", formatted, reparsed, ok)
	}
	midpoint, ok := new(big.Float).SetPrec(4).SetString("31")
	if !ok || midpoint.Cmp(x) != 0 {
		log.Fatalf("31 should round to 32 at precision four: got %v", midpoint)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
