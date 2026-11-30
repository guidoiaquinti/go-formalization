package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	X, Z, Want                                                  string
	N, Cap, Len, Nil, Negative, FactorNegative, Alias, Exponent int
	Factor, Base, PowBase                                       uint64
}

func vector(words ...big.Word) string { return new(big.Int).SetBits(words).String() }

func main() {
	const width = strconv.IntSize
	high, max := uint64(1)<<(width-1), uint64(^uint(0))
	initial := vector(91, 92, 93)
	isZero := fmt.Sprintf("%d:%d|1|0:0:1:1:0:0:0|0x0", high, width-1)
	zeroFactor := fmt.Sprintf("%d:1|0|0:3:0:1:%s:%s:1|0xabc", max, initial, initial)
	reuse := vector(6, 0, 93)
	multiply := fmt.Sprintf("%d:%d|1|1:3:0:1:%s:%s:0|0x2", high, width-1, reuse, reuse)
	full := vector(big.Word(max))
	grown := vector(big.Word(max-1), 1)
	growth := fmt.Sprintf("%d:1|1|2:6:0:0:%s:%s:1|0x%x", high, grown, full, max)
	cases := []fixture{
		{X: "0", Z: "0", Want: isZero, Nil: 1, Base: 2, Exponent: -1},
		{X: "2748", Z: initial, Want: zeroFactor, N: 1, Cap: 3, Len: 2, Negative: 1, Factor: 0, Base: max, PowBase: high, Exponent: 2},
		{X: "2", Z: initial, Want: multiply, N: 1, Cap: 3, Len: 1, Negative: 1, FactorNegative: 1, Factor: 3, Base: 2, PowBase: max, Exponent: 2},
		{X: full, Z: full, Want: growth, N: 1, Cap: 1, Len: 1, FactorNegative: 1, Alias: 1, Factor: 2, Base: high, PowBase: 0, Exponent: 0},
	}
	f, err := os.CreateTemp("", "review-nat-scalar-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, width, c.X, c.N, c.Z, c.Cap, c.Len, c.Nil, c.Negative, c.FactorNegative, c.Factor, c.Base, c.PowBase, c.Exponent)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_SCALAR", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatScalar", "difftest/math/big/nat-scalar/testdata/scalar_test.go"))
	rows := check.LeanRows("godiff-math-big-nat-scalar", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d gave %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, field int
		wrong      string
	}{
		{0, 0, fmt.Sprintf("%d:%d", high/2, width-2)}, {0, 1, "0"},
		{1, 1, "1"}, {1, 2, fmt.Sprintf("0:3:0:1:%s:%s:0", initial, initial)}, {1, 3, "0xABC"},
		{2, 2, fmt.Sprintf("1:3:0:1:%s:%s:0", vector(6, 92, 93), vector(6, 92, 93))},
		{3, 2, fmt.Sprintf("2:6:0:0:%s:%s:1", grown, grown)},
	} {
		if strings.Split(rows[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted %q", m.row, m.field, m.wrong)
		}
	}
	log.Print("four literal scalar fixtures passed with Go and Lean, rejecting seven wrong observations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
