package main

import (
	"bytes"
	"fmt"
	"go/constant"
	"log"
	"math"
	"math/big"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	word uint64
	want string
}

func main() {
	power := func(exponent uint) string {
		return new(big.Int).Lsh(big.NewInt(1), exponent).String()
	}
	rows := []fixture{
		{0x0000000000000000, "0/1"},
		{0x8000000000000000, "0/1"},
		{0x0000000000000001, "1/" + power(1074)},
		{0x8000000000000002, "-1/" + power(1073)},
		{0x000fffffffffffff, "4503599627370495/" + power(1074)},
		{0x0010000000000000, "1/" + power(1022)},
		{0x3ff8000000000000, "3/2"},
		{0xbff8000000000000, "-3/2"},
		{0x7ff0000000000000, "unknown"},
		{0xfff0000000000000, "unknown"},
		{0x7ff0000000000001, "unknown"},
		{0xfff8000000000001, "unknown"},
	}
	var input bytes.Buffer
	for _, c := range rows {
		fmt.Fprintln(&input, c.word)
	}
	got := check.LeanRows("godiff-go-constant-make-float64", len(rows), &input)
	for i, c := range rows {
		result := constant.MakeFloat64(math.Float64frombits(c.word))
		want := c.want
		if want == "unknown" {
			if result.Kind() != constant.Unknown || constant.Val(result) != nil {
				log.Fatalf("%016x: Go produced %v instead of Unknown", c.word, result)
			}
		} else {
			r, ok := constant.Val(result).(*big.Rat)
			if !ok || result.Kind() != constant.Float || r.String() != want {
				log.Fatalf("%016x: Go produced %v instead of exact rational %s", c.word, constant.Val(result), want)
			}
		}
		if got[i] != want {
			log.Fatalf("%016x: Lean %q expected %q", c.word, got[i], want)
		}
	}
	mutants := []struct {
		row   int
		wrong string
	}{
		{1, "-0/1"},
		{2, "0/1"},
		{3, "-2/" + power(1074)},
		{5, "1/" + power(1023)},
		{6, "1/1"},
		{7, "3/2"},
		{8, "1/0"},
		{11, "0/1"},
	}
	for i, m := range mutants {
		if got[m.row] == m.wrong {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	fmt.Printf("MakeFloat64 review: %d exact Go/Lean cases and %d mutants rejected\n", len(rows), len(mutants))
}
