package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Kind, Precision, Mode, Accuracy int
	Sig                             uint64
	Negative                        bool
	Exp, Delta                      int64
	Want                            string
}

func main() {
	cases := []fixture{
		{1, 11, 1, -1, 3, true, math.MinInt32 + 1, -1, "-2147483647/-2147483647/finite:3:-2:true:11:1:-1|finite:3:-2147483650:true:11:1:0"},
		{1, 11, 1, -1, 3, true, math.MinInt32, -1, "-2147483648/-2147483648/finite:3:-2:true:11:1:-1|zero:true:11:1:1"},
		{1, 11, 1, 1, 3, false, math.MaxInt32 - 1, 1, "2147483646/2147483646/finite:3:-2:false:11:1:1|finite:3:2147483645:false:11:1:0"},
		{1, 11, 1, -1, 3, false, math.MaxInt32, 1, "2147483647/2147483647/finite:3:-2:false:11:1:-1|infinity:false:11:1:1"},
		{0, 11, 1, -1, 0, true, 0, 17, "0/0/zero:true:11:1:-1|zero:true:11:1:-1"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			fixture{1, 11, 1, 0, 3, false, 1, math.MaxInt64, "1/1/finite:3:-2:false:11:1:0|zero:false:11:1:-1"},
			fixture{1, 11, 1, 0, 3, true, -1, math.MinInt64, "-1/-1/finite:3:-2:true:11:1:0|infinity:true:11:1:-1"},
		)
	}
	f, err := os.CreateTemp("", "golean-review-float-mant-exp-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		sign := 0
		if c.Negative {
			sign = 1
		}
		fmt.Fprintln(&input, c.Kind, sign, c.Sig, c.Exp, c.Precision, c.Mode, c.Accuracy, c.Delta)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_MANT_EXP", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatMantExp", "difftest/math/big/float-mant-exp/testdata/mant_test.go"))
	var allowed, count int
	for i, got := range check.LeanRows("godiff-math-big-float-mant-exp", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		fields := strings.Split(got, "|")
		if !strings.HasPrefix(fields[0], "0/0/") {
			count++
		}
		if i != 4 {
			parts := strings.Split(fields[1], ":")
			last := len(parts) - 1
			if parts[last] != strconv.Itoa(cases[i].Accuracy) {
				allowed++
			}
		}
	}
	if count != len(cases)-1 || allowed != len(cases)-1 {
		log.Fatalf("mutation mismatches %d,%d", count, allowed)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %d,%d\n", len(cases), count, allowed)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
