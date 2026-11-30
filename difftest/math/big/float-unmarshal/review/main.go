package main

import (
	"fmt"
	"log"
	"math/big"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	rows := []struct {
		input, value, diagnostic                   string
		precision, mode, resultPrecision, accuracy int
	}{
		{"", "0", `math/big: cannot unmarshal "" into a *big.Float (EOF)`, 0, 0, 0, 0},
		{"-.", "-0", `math/big: cannot unmarshal "-." into a *big.Float (number has no digits)`, 5, 4, 5, 0},
		{"1\x00", "8p-3", `math/big: cannot unmarshal "1\x00" into a *big.Float (expected end of string, found '\x00')`, 4, 0, 4, 0},
		{"-1.75!", "-2p+0", `math/big: cannot unmarshal "-1.75!" into a *big.Float (expected end of string, found '!')`, 2, 0, 2, -1},
		{"-Inf", "-Inf", "", 0, 0, 0, 0},
	}
	var text strings.Builder
	for _, row := range rows {
		fmt.Fprint(&text, row.precision, " ", row.mode)
		for i := range len(row.input) {
			fmt.Fprint(&text, " ", row.input[i])
		}
		fmt.Fprintln(&text)
	}
	for i, modeled := range check.LeanRows("godiff-math-big-float-unmarshal", len(rows), strings.NewReader(text.String())) {
		row := rows[i]
		z := new(big.Float).SetPrec(uint(row.precision)).SetMode(big.RoundingMode(row.mode))
		err := z.UnmarshalText([]byte(row.input))
		diagnostic := ""
		if err != nil {
			diagnostic = err.Error()
		}
		if diagnostic != row.diagnostic || z.Text('b', 0) != row.value ||
			int(z.Prec()) != row.resultPrecision || int(z.Mode()) != row.mode || int(z.Acc()) != row.accuracy {
			log.Fatalf("native row %d: %s p=%d m=%d a=%d error=%q", i, z.Text('b', 0), z.Prec(), z.Mode(), z.Acc(), diagnostic)
		}
		var encoded []string
		for j := range len(row.diagnostic) {
			encoded = append(encoded, strconv.Itoa(int(row.diagnostic[j])))
		}
		want := fmt.Sprintf("%s:%d:%d:%d|%s", row.value, row.resultPrecision, row.mode, row.accuracy, strings.Join(encoded, ","))
		if modeled != want {
			log.Fatalf("Lean row %d: %q want %q", i, modeled, want)
		}
	}
	fmt.Printf("%d independent Float.UnmarshalText literals passed\n", len(rows))
}
