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
	Kind, Offset, Mode int
	Negative           bool
	Significand, Want  string
}

func main() {
	const (
		s32   = uint64(1) << 31
		s64   = uint64(1) << 63
		inf32 = uint64(0x7f800000)
		inf64 = uint64(0x7ff0000000000000)
	)
	var cases []fixture
	add := func(kind, offset int, negative bool, sig string, b32 uint64, a32 int, b64 uint64, a64 int) {
		for _, mode := range []int{2, 3, 4, 5} {
			cases = append(cases, fixture{kind, offset, mode, negative, sig, fmt.Sprintf("%d:%d|%d:%d", b32, a32, b64, a64)})
		}
	}
	add(1, -150, false, "1", 0, -1, (1023-150)<<52, 0)
	add(1, -150, false, "3", 2, 1, (1023-149)<<52|1<<51, 0)
	add(1, -1075, true, "1", s32, 1, s64, 1)
	add(1, -1075, true, "3", s32, 1, s64|2, -1)
	add(1, 103, false, "33554431", inf32, 1, (1023+127)<<52|((1<<52)-(1<<28)), 0)
	add(1, 970, true, "18014398509481983", s32|inf32, -1, s64|inf64, -1)
	add(0, 0, true, "0", s32, 0, s64, 0)
	add(2, 0, true, "0", s32|inf32, 0, s64|inf64, 0)
	f, err := os.CreateTemp("", "golean-review-float-ieee-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		sign := 0
		if c.Negative {
			sign = 1
		}
		fmt.Fprintln(&input, c.Kind, sign, c.Significand, c.Offset, c.Mode)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_IEEE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatIEEE", "difftest/math/big/float-ieee/testdata/ieee_test.go"))
	var mismatches [2]int
	for i, got := range check.LeanRows("godiff-math-big-float-ieee", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		for j, field := range strings.Split(got, "|") {
			if !strings.HasSuffix(field, ":0") {
				mismatches[j]++
			}
		}
	}
	if want := [2]int{24, 12}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, exact-accuracy mutant mismatches %v\n", len(cases), mismatches)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
