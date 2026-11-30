package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Exponent, N  int
	Digits, Want string
}

const spare = "\x00\xff"

func wire(s string) string {
	cells := make([]string, len(s))
	for i := range len(s) {
		cells[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(cells, ",")
}

func state(length, exponent int, raw string) string {
	return fmt.Sprintf("%d:%d:%s", length, exponent, wire(raw+spare))
}

func observation(rendered string, at byte, up string, rounded, higher, lower, trimmed, appended string) string {
	return strings.Join([]string{wire(rendered), strconv.Itoa(int(at)), up, rounded, higher, lower, trimmed, wire(appended)}, "|")
}

func main() {
	cases := []fixture{
		{1, 1, "25", observation("2.5", '5', "false", state(1, 1, "25"), state(1, 1, "35"), state(1, 1, "25"), state(2, 1, "2500"), spare+"250")},
		{3, 2, "995", observation("995", '5', "true", state(1, 4, "195"), state(1, 4, "195"), state(2, 3, "995"), state(3, 3, "99500"), spare+"99500")},
		{-1, 3, "1001", observation("0.01001", '1', "false", state(1, -1, "1001"), state(3, -1, "1011"), state(1, -1, "1001"), state(4, -1, "100100"), spare+"1001000")},
		{3, -1, "", observation("0", '0', "-", state(0, 3, ""), state(0, 3, ""), state(0, 3, ""), state(0, 0, "00"), spare)},
	}
	f, err := os.CreateTemp("", "review-decimal-round-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprint(&input, c.Exponent, " ", c.N)
		for i := range len(c.Digits) {
			fmt.Fprint(&input, " ", c.Digits[i])
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_DECIMAL_ROUND", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanDecimalRound", "difftest/math/big/decimal-round/testdata/round_test.go"))
	rows := check.LeanRows("godiff-math-big-decimal-round", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d gave %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, field int
		wrong      string
	}{
		{0, 0, wire("25")}, {3, 1, "0"}, {0, 2, "true"}, {0, 3, state(1, 1, "35")},
		{1, 4, state(1, 3, "195")}, {2, 5, state(3, -1, "1001")}, {3, 6, state(0, 3, "00")}, {0, 7, wire("250")},
	} {
		if strings.Split(rows[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted mutant %q", m.row, m.field, m.wrong)
		}
	}
	log.Print("four pinned decimal fixtures passed with Go and Lean, rejecting eight wrong expectations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
