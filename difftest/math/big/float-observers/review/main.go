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

type fixture struct {
	Form, Sign, Exp, Acc, Mode int
	Prec                       uint32
	Lo, Hi                     uint64
	Want                       string
}

func main() {
	cases := []fixture{
		{0, 1, 0, -128, 255, 0, 0, 0, "0|true|false|true|0|0|-128|255|Accuracy(-128)|RoundingMode(255)"},
		{2, 1, 0, 1, 4, 200, 0, 0, "-1|true|true|false|200|0|1|4|Above|ToNegativeInf"},
		{1, 0, 0, 0, 1, 99, 1 << 63, 0, "1|false|false|false|99|1|0|1|Exact|ToNearestAway"},
		{1, 0, 1, -1, 5, 129, 0, 1 << 63, "1|false|false|true|129|1|-1|5|Below|ToPositiveInf"},
		{1, 1, 124, 127, 0, 200, 8, 1 << 63, "-1|true|false|false|200|125|127|0|Accuracy(127)|ToNearestEven"},
		{1, 1, 125, 0, 3, 200, 8, 1 << 63, "-1|true|false|true|200|125|0|3|Exact|AwayFromZero"},
	}
	file, err := os.CreateTemp("", "float-observer-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, c.Form, c.Sign, c.Prec, c.Exp, c.Lo, c.Hi, c.Acc, c.Mode)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_FLOAT_OBSERVERS", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatObservers", "difftest/math/big/float-observers/testdata/observe_test.go"))
	rows := check.LeanRows("godiff-big-float-observers", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "-1"}, {0, 1, "false"}, {1, 2, "false"}, {1, 3, "true"}, {1, 4, "0"},
		{3, 5, "65"}, {4, 5, "128"}, {4, 3, "true"}, {5, 3, "false"}, {0, 6, "128"}, {0, 7, "0"},
		{0, 8, "Accuracy(128)"}, {0, 9, "RoundingMode(-1)"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Six pinned Go and Lean fixtures reject thirteen incorrect observations.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
