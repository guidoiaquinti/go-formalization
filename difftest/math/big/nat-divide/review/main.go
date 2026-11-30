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
	U, V, Q, R, Want             string
	M, N, QCap, RCap, QNil, RNil int
	Stack                        bool
}

func vector(words ...big.Word) string {
	return new(big.Int).SetBits(words).String()
}

func window(length int, words ...big.Word) string {
	raw := vector(words...)
	return fmt.Sprintf("%d:%d:0:1:%s:%s", length, len(words), raw, raw)
}

func main() {
	q := vector(91, 92)
	short := window(1, 2, 92) + "/" + window(0, 93)
	smaller := window(0, 91, 92) + "/" + window(1, 7, 94)
	large := window(1, 2, 92) + "/" + window(1, 1, 0, 0, 96)
	high := big.Word(1) << (strconv.IntSize - 1)
	alreadyNormalized := window(1, 1, 92) + "/" + window(1, 1, 0, 0, 96)
	divisor := make([]big.Word, 40)
	divisor[0], divisor[39] = 1, 1
	rest := make([]big.Word, 42)
	rest[0], rest[40], rest[41] = 93, 95, 96
	cleared := make([]big.Word, 42)
	cleared[41] = 96
	equal := window(1, 1, 92) + "/" + window(0, cleared...)
	cases := []fixture{
		{"6", "3", q, "93", short + "|-", 1, 1, 2, 1, 0, 0, false},
		{"7", vector(1, 1), q, vector(93, 94), smaller + "|-", 1, 2, 2, 2, 0, 0, true},
		{vector(3, 2), vector(1, 1), q, vector(93, 94, 95, 96), large + "|" + large, 2, 2, 2, 4, 0, 0, false},
		{vector(2, high), vector(1, high), q, vector(93, 94, 95, 96), alreadyNormalized + "|" + alreadyNormalized, 2, 2, 2, 4, 0, 0, true},
		{vector(divisor...), vector(divisor...), q, vector(rest...), equal + "|" + equal, 40, 40, 2, 42, 0, 0, true},
	}
	f, err := os.CreateTemp("", "review-nat-divide-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, strconv.IntSize, c.Q, c.QCap, c.QNil, c.R, c.RCap, c.RNil, c.U, c.M, c.V, c.N)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_DIVIDE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatDivide", "difftest/math/big/nat-divide/testdata/divide_test.go"))
	rows := check.LeanRows("godiff-math-big-nat-divide", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d gave %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, call, output int
		wrong             string
	}{
		{0, 0, 1, window(0, 0)},
		{1, 0, 0, window(0, 0, 92)},
		{2, 1, 0, window(1, 1, 92)},
		{2, 1, 1, window(1, 1, 0, 95, 96)},
		{3, 1, 1, window(1, 2, 0, 0, 96)},
		{4, 1, 1, window(0, rest...)},
	} {
		calls := strings.Split(rows[m.row], "|")
		if strings.Split(calls[m.call], "/")[m.output] == m.wrong {
			log.Fatalf("row %d accepted wrong call %d output %d: %q", m.row, m.call, m.output, m.wrong)
		}
	}
	log.Print("five literal natural division fixtures passed on Go and Lean, rejecting six wrong observations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
