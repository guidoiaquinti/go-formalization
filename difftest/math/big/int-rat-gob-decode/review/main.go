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

type fixture struct {
	Seed  int
	Bytes []byte
	Want  string
}

func main() {
	const short = "Rat.GobDecode: buffer too small"
	const length = "Rat.GobDecode: invalid length"
	cases := []struct {
		fixture
		want32, altered string
	}{
		{fixture{1, nil, "false:0|;false:0/false:0|"}, "", "true:37|;true:37/true:19|"},
		{fixture{0, []byte{3}, "true:0|;false:0/false:0|" + short}, "", "false:0|;false:0/false:0|" + short},
		{fixture{1, []byte{3, 0, 0, 0, 1, 0, 7}, "true:65543|;true:0/true:7|"}, "", "true:65543|;false:0/false:7|"},
		{fixture{1, []byte{2, 0, 0, 0, 0}, "false:0|;false:0/true:0|"}, "", "false:0|;false:0/false:0|"},
		{fixture{2, nil, "-|panic;-|panic"}, "", "-|;-|"},
		{fixture{2, []byte{2, 0, 0, 0, 0}, "-|panic;-|panic"}, "", "-|;-|"},
		{fixture{2, []byte{0}, "-|Int.GobDecode: encoding version 0 not supported;-|" + short}, "", "-|panic;-|panic"},
		{fixture{2, []byte{0, 0, 0, 0, 0}, "-|Int.GobDecode: encoding version 0 not supported;-|Rat.GobDecode: encoding version 0 not supported"}, "", "-|panic;-|panic"},
		{fixture{1, []byte{2, 0x7f, 0xff, 0xff, 0xfa}, "false:2147483642|;true:37/true:19|" + short}, "", ""},
		{fixture{1, []byte{2, 0x7f, 0xff, 0xff, 0xfb}, "false:2147483643|;true:37/true:19|" + short}, "false:2147483643|;true:37/true:19|" + length, ""},
		{fixture{2, []byte{2, 0xff, 0xff, 0xff, 0xff}, "-|panic;-|" + short}, "-|panic;-|" + length, ""},
	}
	file, err := os.CreateTemp("", "go-lean-int-rat-decode-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	var want []string
	for _, c := range cases {
		for _, width := range []int{32, 64} {
			receipt := c.Want
			if width == 32 && c.want32 != "" {
				receipt = c.want32
			}
			want = append(want, receipt)
			fmt.Fprint(&input, width, " ", c.Seed)
			for _, b := range c.Bytes {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
			if width == strconv.IntSize {
				native := c.fixture
				native.Want = receipt
				must(enc.Encode(native))
			}
		}
	}
	must(file.Close())
	for i, got := range check.LeanRows("godiff-math-big-int-rat-gob-decode", len(want), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
		if got == cases[i/2].altered {
			log.Fatalf("fixture %d: altered observation survived", i)
		}
	}
	must(os.Setenv("GOLEAN_INT_RAT_GOB", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntRatGobDecode", "difftest/math/big/int-rat-gob-decode/testdata/decode_test.go"))
	fmt.Printf("passed %d native fixtures and %d width-specific Lean observations\n", len(cases), len(want))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
