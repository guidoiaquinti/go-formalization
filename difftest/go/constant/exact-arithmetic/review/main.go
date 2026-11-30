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

type operand struct {
	Tag         int
	Numerator   string
	Denominator int64
}

type fixture struct {
	Left, Right operand
	Want        string
}

func main() {
	intValue := func(n string) operand { return operand{0, n, 1} }
	ratValue := func(n string, d int64) operand { return operand{1, n, d} }
	unknown := operand{2, "0", 1}
	cases := []fixture{
		{intValue("9223372036854775807"), intValue("1"), "large:9223372036854775808|small:9223372036854775806|small:9223372036854775807|rational:9223372036854775807/1"},
		{intValue("9223372036854775808"), intValue("-1"), "small:9223372036854775807|large:9223372036854775809|small:-9223372036854775808|rational:-9223372036854775808/1"},
		{ratValue("1", 2), ratValue("1", 2), "rational:1/1|rational:0/1|rational:1/4|rational:1/1"},
		{ratValue("-2", 3), ratValue("-4", 5), "rational:-22/15|rational:2/15|rational:8/15|rational:5/6"},
		{ratValue("3", 2), intValue("-4"), "rational:-5/2|rational:11/2|rational:-6/1|rational:-3/8"},
		{intValue("5"), ratValue("0", 1), "rational:5/1|rational:5/1|rational:0/1|panic:division by zero"},
		{unknown, intValue("0"), "unknown|unknown|unknown|unknown"},
		{ratValue("0", 1), unknown, "unknown|unknown|unknown|unknown"},
	}
	file, err := os.CreateTemp("", "constant-exact-arithmetic-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		a, b := c.Left, c.Right
		fmt.Fprintln(&input, a.Tag, a.Numerator, a.Denominator, b.Tag, b.Numerator, b.Denominator)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_ARITHMETIC", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanExactArithmetic", "difftest/go/constant/exact-arithmetic/testdata/arithmetic_test.go"))
	rows := check.LeanRows("godiff-go-constant-exact-arithmetic", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q, want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "small:-9223372036854775808"}, {1, 0, "large:9223372036854775807"}, {2, 0, "small:1"},
		{3, 1, "rational:-2/15"}, {2, 1, "rational:0/4"}, {1, 2, "large:-9223372036854775808"},
		{4, 2, "small:-6"}, {3, 2, "rational:-8/15"}, {0, 3, "small:9223372036854775807"}, {4, 3, "rational:3/8"},
		{5, 3, "unknown"}, {6, 3, "panic:division by zero"}, {7, 2, "rational:0/1"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Eight pinned Go and Lean fixtures reject thirteen incorrect arithmetic observations.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
