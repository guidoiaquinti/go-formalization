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

type fixture struct {
	A, B, N, K   int64
	U, V         uint64
	Radicand     string
	Alias, Stack bool
	Want         string
}

func main() {
	cases := []fixture{
		{8, 7, -1, 0, 3, 2, "0", false, false, "1|1|0|0|0"},
		{-9, -7, 12, 10, 0, math.MaxUint64, "-4", true, true, "-504|0|66|square root of negative number|-"},
		{-2, 1, 12, 2, math.MaxUint64 - 1, math.MaxUint64, "-4", false, true,
			"0|340282366920938463408034375210639556610|66|square root of negative number|-"},
		{math.MinInt64, math.MinInt64 + 1, math.MaxInt64, 2, math.MaxUint64, math.MaxUint64, "340282366920938463463374607431768211455", true, true,
			"85070591730234615856620279821087277056|18446744073709551615|42535295865117307919086767873688862721|18446744073709551615|18446744073709551615"},
		{-1, -1, 4, -1, 10, 10, "340282366920938463463374607431768211456", false, false,
			"-1|10|0|18446744073709551616|18446744073709551616"},
		{4, 6, 4, 5, 4, 6, "340282366920938463463374607431768211457", true, false,
			"120|120|0|18446744073709551616|18446744073709551616"},
		{0, 0, 0, 0, 0, 0, "1", true, true, "0|0|1|1|1"},
	}
	f, err := os.CreateTemp("", "int-combin-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, c.A, c.B, c.U, c.V, c.N, c.K, c.Radicand)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_INT_COMBIN", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntCombin", "difftest/math/big/int-combin/testdata/combin_test.go"))
	rows := check.LeanRows("godiff-math-big-int-combin", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "0"}, {0, 1, "0"}, {0, 2, "1"}, {1, 0, "504"}, {1, 1, "1"},
		{1, 3, "2"}, {2, 0, "1"}, {2, 1, "18446744073709551614"}, {3, 2, "0"},
		{3, 3, "18446744073709551616"}, {3, 4, "18446744073709551616"},
		{4, 3, "18446744073709551615"}, {5, 4, "18446744073709551617"}, {6, 2, "0"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Seven pinned Go and Lean literals reject fourteen incorrect observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
