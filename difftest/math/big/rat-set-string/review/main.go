package main

import (
	"fmt"
	"log"
	"math/big"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	spelling      string
	receiver      int
	want, altered string
}

func native(c fixture) (receipt string) {
	var z *big.Rat
	if c.receiver == 1 {
		z = new(big.Rat)
	}
	if c.receiver == 2 {
		z = big.NewRat(-7, 13)
	}
	defer func() {
		if v := recover(); v != nil {
			if _, ok := v.(runtime.Error); z != nil || !ok {
				panic(v)
			}
			receipt = "panic"
		}
	}()
	out, ok := z.SetString(c.spelling)
	if !ok {
		if out != nil {
			log.Fatalf("%q: failed parse returned receiver", c.spelling)
		}
		return "failed"
	}
	if out != z {
		log.Fatalf("%q: success returned another receiver", c.spelling)
	}
	return out.String()
}

func main() {
	cases := []fixture{
		{"1e1000001", 2, "failed", "1/1"},
		{"1p-10000001", 2, "failed", "1/1"},
		{"0e1000001", 2, "0/1", "failed"},
		{"-0p10000001", 2, "0/1", "failed"},
		{"0e9223372036854775808", 2, "failed", "0/1"},
		{"0e-9223372036854775808", 2, "0/1", "failed"},
		{"-0xA/0b10", 2, "-5/1", "-10/2"},
		{"+012/0o6", 2, "5/3", "2/1"},
		{"1/-2", 2, "failed", "-1/2"},
		{"1/2 ", 2, "failed", "1/2"},
		{"0x1.8p-1", 2, "3/4", "-7/13"},
		{"", 0, "failed", "panic"},
		{"?", 0, "panic", "failed"},
	}
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprint(&input, c.receiver)
		for _, b := range []byte(c.spelling) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	for i, result := range check.LeanRows("godiff-math-big-rat-set-string", len(cases), strings.NewReader(input.String())) {
		c := cases[i]
		if got := native(c); got != c.want || result != c.want {
			log.Fatalf("%q: native %q Lean %q want %q", c.spelling, got, result, c.want)
		}
		if result == c.altered {
			log.Fatalf("%q: altered result survived", c.spelling)
		}
	}
	// Observe inclusive caps directly without formatting the large results.
	for _, c := range []struct {
		spelling string
		base     int64
		power    int
	}{
		{"1p10000000", 2, 10000000},
		{"1e-1000000", 10, 1000000},
	} {
		z := big.NewRat(-7, 13)
		out, ok := z.SetString(c.spelling)
		if !ok || out != z {
			log.Fatalf("%q: exact cap rejected", c.spelling)
		}
		magnitude := new(big.Int).Exp(big.NewInt(c.base), big.NewInt(int64(c.power)), nil)
		numerator, denominator := magnitude, big.NewInt(1)
		if c.spelling == "1e-1000000" {
			numerator, denominator = denominator, numerator
		}
		if out.Num().Cmp(numerator) != 0 || out.Denom().Cmp(denominator) != 0 {
			log.Fatalf("%q: wrong value at exact cap", c.spelling)
		}
	}
	fmt.Printf("passed %d literal Go/Lean cases and two native inclusive-cap checks\n", len(cases))
}
