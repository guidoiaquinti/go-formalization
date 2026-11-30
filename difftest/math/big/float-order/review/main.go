package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type operand struct {
	Form, Sign, Limbs int
	Exp               int32
	High, Low         uint64
}
type fixture struct {
	X, Y operand
	Want string
}

func main() {
	finite := func(sign int, e int32, high, low uint64, limbs int) operand {
		return operand{1, sign, limbs, e, high, low}
	}
	const half uint64 = 1 << 63
	cases := []fixture{
		{operand{Form: 0, Sign: 1}, operand{}, "0|0|0|-"},
		{operand{Form: 2, Sign: 1}, finite(1, math.MaxInt32, half, 0, 1), "-2|-1|-1|-"},
		{finite(0, math.MinInt32, half, 0, 1), operand{Form: 2}, "1|2|-1|-"},
		{finite(1, 8, half, 0, 1), finite(1, 8, half, 1, 2), "-1|-1|1|-1"},
		{finite(0, 8, half, 0, 1), finite(0, 8, half, 0, 2), "1|1|0|0"},
		{finite(0, 9, half, 0, 1), finite(0, 8, ^uint64(0), 0, 1), "1|1|1|1"},
		{finite(0, 8, half, 1, 2), finite(1, 8, half, 0, 1), "1|-1|1|1"},
		{finite(0, math.MinInt32, half, 0, 1), finite(0, math.MaxInt32, half, 0, 1), "1|1|-1|-1"},
	}
	file, err := os.CreateTemp("", "float-order-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		for _, v := range []operand{c.X, c.Y} {
			fmt.Fprint(&input, v.Form, " ", v.Sign, " ", v.Exp, " ", v.High, " ", v.Low, " ", v.Limbs, " ")
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FLOAT_ORDER", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatOrder", "difftest/math/big/float-order/testdata/order_test.go"))
	rows := check.LeanRows("godiff-math-big-float-order", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "-1"}, {0, 2, "-1"}, {1, 0, "-1"}, {2, 1, "1"}, {3, 2, "-1"}, {3, 3, "0"},
		{4, 3, "-1"}, {5, 3, "-1"}, {6, 3, "-1"}, {7, 3, "1"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Eight pinned Go and Lean fixtures reject ten incorrect float-order observations.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
