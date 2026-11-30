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
	X, Y, Want                    string
	N, M, ProductSize, SquareSize int
}

// The small coefficients are literal expansions in a power-of-word radix.
func polynomial(half int, coefficients ...big.Word) string {
	words := make([]big.Word, half*(len(coefficients)-1)+1)
	for i, c := range coefficients {
		words[i*half] = c
	}
	return new(big.Int).SetBits(words).String()
}

func main() {
	const bad = "panic:bad karatsuba length"
	const badSquare = "panic:bad karatsubaSqr length"
	cases := []fixture{
		{"0", "0", "0|0", 0, 0, 0, 0},
		{polynomial(20, 2, 3), polynomial(20, 5, 7), polynomial(20, 10, 29, 21) + "|" + polynomial(20, 4, 12, 9), 40, 40, 80, 80},
		{polynomial(41, 3, 2), polynomial(41, 5, 7), polynomial(41, 15, 31, 14) + "|" + polynomial(41, 9, 12, 4), 81, 81, 162, 162},
		{"2", "3", bad + "|" + badSquare, 1, 2, 4, 1},
		{"2", "3", bad + "|4", 1, 1, 1, 2},
	}
	f, err := os.CreateTemp("", "review-karatsuba-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, strconv.IntSize, c.X, c.N, c.Y, c.M, c.ProductSize, c.SquareSize)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_KARATSUBA", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanKaratsuba", "difftest/math/big/karatsuba/testdata/karatsuba_test.go"))
	rows := check.LeanRows("godiff-math-big-karatsuba", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d gave %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, field int
		wrong      string
	}{
		{1, 0, polynomial(20, 10, 33, 21)},
		{2, 0, polynomial(41, 15, 27, 14)},
		{2, 1, polynomial(41, 9, 14, 4)},
		{3, 0, "6"}, {3, 1, "4"}, {4, 0, "6"},
	} {
		if strings.Split(rows[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted %q", m.row, m.field, m.wrong)
		}
	}
	log.Print("five literal Karatsuba fixtures passed on Go and Lean, rejecting six wrong observations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
