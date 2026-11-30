package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type state struct {
	Kind, Offset, Precision, Mode int
	Significand                   uint64
	Negative                      bool
}
type fixture struct {
	X, Y                   state
	Precision, Mode, Alias int
	N, D, Want             string
}

func main() {
	one := state{Kind: 1, Precision: 64, Significand: 1}
	pos := state{Kind: 1, Offset: -2, Precision: 64, Significand: 5}
	neg := pos
	neg.Negative = true
	minusZero := state{Precision: 81, Negative: true}
	plusZero := state{Precision: 65}
	minusInf := state{Kind: 2, Precision: 73, Mode: 2, Negative: true}
	plusInf := state{Kind: 2, Precision: 61}
	const panicNaN = "panic:division of zero by zero or infinity by infinity:"
	cases := []fixture{
		{pos, one, 2, 0, 0, "5", "4", "1/1:false:2:0:-1|1/1:false:2:0:-1"},
		{pos, one, 2, 1, 0, "5", "4", "3/2:false:2:1:1|3/2:false:2:1:1"},
		{neg, one, 2, 2, 0, "-5", "4", "1/1:true:2:2:1|1/1:true:2:2:1"},
		{neg, one, 2, 3, 0, "-5", "4", "3/2:true:2:3:-1|3/2:true:2:3:-1"},
		{neg, one, 2, 4, 0, "-5", "4", "3/2:true:2:4:-1|3/2:true:2:4:-1"},
		{neg, one, 2, 5, 0, "-5", "4", "1/1:true:2:5:1|1/1:true:2:5:1"},
		{one, state{Kind: 1, Precision: 3, Mode: 5, Significand: 3}, 2, 0, 2, "1", "3", "3/8:false:3:5:1|3/8:false:2:0:1"},
		{minusZero, one, 0, 0, 0, "3", "4", "0:true:81:0:0|3/4:false:64:0:0"},
		{one, minusZero, 2, 3, 0, "0", "1", "inf:true:2:3:0|0:false:2:3:0"},
		{plusZero, minusInf, 2, 1, 0, "2", "4", "0:true:2:1:0|1/2:false:2:1:0"},
		{minusZero, plusZero, 0, 5, 0, "0", "1", panicNaN + "0:false:81:5:0|0:false:64:5:0"},
		{minusInf, plusInf, 0, 0, 1, "-7", "1", panicNaN + "0:false:73:2:0|7/1:true:64:0:0"},
	}
	file, err := os.CreateTemp("", "float-quotient-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		for _, x := range []state{c.X, c.Y} {
			neg := 0
			if x.Negative {
				neg = 1
			}
			fmt.Fprint(&input, x.Kind, " ", neg, " ", x.Significand, " ", x.Offset, " ", x.Precision, " ", x.Mode, " ")
		}
		fmt.Fprintln(&input, c.Precision, c.Mode, c.Alias, c.N, c.D)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FLOAT_QUOTIENT", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatQuotient", "difftest/math/big/float-quotient/testdata/quotient_test.go"))
	rows := check.LeanRows("godiff-math-big-float-quotient", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "3/2:false:2:0:1"}, {1, 1, "1/1:false:2:1:-1"}, {2, 0, "1/1:true:2:2:-1"},
		{4, 1, "1/1:true:2:4:1"}, {5, 1, "3/2:true:2:5:-1"}, {6, 0, "3/8:false:2:0:1"},
		{7, 0, "0:false:81:0:0"}, {7, 1, "3/4:false:0:0:0"}, {8, 0, "inf:false:2:3:0"},
		{10, 0, panicNaN + "0:true:81:5:0"}, {11, 0, panicNaN + "inf:true:73:2:0"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Twelve pinned Go and Lean fixtures reject eleven incorrect quotient observations.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
