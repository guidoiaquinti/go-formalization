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
	U, V, Want string
	M, N       int
	Pair       [4]uint64
}

func vector(words ...big.Word) string { return new(big.Int).SetBits(words).String() }

func main() {
	const width = strconv.IntSize
	high := big.Word(1) << (width - 1)
	max := uint64(^uint(0))
	v := vector(3, high)
	q := vector(2, 1)
	divisor := make([]big.Word, 40)
	divisor[0], divisor[39] = 3, high
	dividend := make([]big.Word, 41)
	dividend[0], dividend[1], dividend[40] = 13, 3, high+1
	expected := func(quotient, remainder string, greater bool) string {
		pair := quotient + ":" + remainder
		return fmt.Sprintf("%s|%s|%t", pair, pair, greater)
	}
	cases := []fixture{
		{"0", v, expected("0", "0", false), 4, 2, [4]uint64{1, 2, 1, 2}},
		{vector(2, high), v, expected("0", vector(2, high), true), 2, 2, [4]uint64{1, max, 1, max - 1}},
		{v, v, expected("1", "0", false), 2, 2, [4]uint64{1, max, 2, 0}},
		{vector(11, 3, high+1), v, expected(q, "5", true), 4, 2, [4]uint64{2, 0, 1, max}},
		{vector(dividend...), vector(divisor...), expected(q, "7", false), 42, 40, [4]uint64{1, 0, 1, max}},
	}
	f, err := os.CreateTemp("", "review-div-internal-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, width, c.M, c.N, c.U, c.V, c.Pair[0], c.Pair[1], c.Pair[2], c.Pair[3])
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_DIV_INTERNAL", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatDivInternal", "difftest/math/big/nat-div-internal/testdata/divide_test.go"))
	rows := check.LeanRows("godiff-math-big-nat-div-internal", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d gave %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, field int
		wrong      string
	}{
		{0, 0, "17:0"}, {1, 1, "1:0"}, {2, 2, "true"},
		{3, 0, "2:5"}, {4, 1, q + ":0"}, {4, 2, "true"},
	} {
		if strings.Split(rows[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted %q", m.row, m.field, m.wrong)
		}
	}
	log.Print("five literal division work fixtures passed on Go and Lean, rejecting six wrong observations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
