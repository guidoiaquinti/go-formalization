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
	X, Want string
	Above   bool
}

func vector(width int, words ...uint64) string {
	var hex strings.Builder
	for i := len(words) - 1; i >= 0; i-- {
		fmt.Fprintf(&hex, "%0*x", width/4, words[i])
	}
	n, ok := new(big.Int).SetString(hex.String(), 16)
	if !ok {
		log.Fatal("invalid literal mantissa")
	}
	return n.String()
}

func main() {
	f, err := os.CreateTemp("", "review-mantissa-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	var expected []string
	for _, w := range []int{32, 64} {
		type sample struct {
			n      int
			native fixture
		}
		high := uint64(1) << (w - 1)
		firstWord := uint64(1) << 63
		top32 := uint64(1) << 31
		topOne := firstWord + 1
		topTwo := firstWord + 1
		if w == 32 {
			top32++
			topOne = firstWord + 1<<32
			topTwo = topOne + 5
		}
		observation := func(words string, shift int, hi32, hi64 uint64, acc int) string {
			return fmt.Sprintf("%s:%d:%d:%d:%d", words, shift, hi32, hi64, acc)
		}
		cases := []sample{
			{0, fixture{"0", "0:0:0:0:-1", false}},
			{1, fixture{"1", observation(vector(w, high), w-1, 1<<31, firstWord, 1), true}},
			{1, fixture{vector(w, high+1), observation(vector(w, high+1), 0, top32, topOne, -1), false}},
			{2, fixture{vector(w, high, 1), observation(vector(w, 0, high+high/2), w-1, 3<<30, 3<<62, 1), true}},
			{2, fixture{vector(w, 5, high+1), observation(vector(w, 5, high+1), 0, top32, topTwo, -1), false}},
		}
		for _, c := range cases {
			b := 0
			if c.native.Above {
				b = 1
			}
			fmt.Fprintln(&input, w, c.n, c.native.X, b)
			expected = append(expected, c.native.Want)
			if w == strconv.IntSize {
				must(enc.Encode(c.native))
			}
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_MANTISSA", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanMantissa", "difftest/math/big/mantissa/testdata/mantissa_test.go"))
	rows := check.LeanRows("godiff-math-big-mantissa", len(expected), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != expected[i] {
			log.Fatalf("row %d gave %q, want %q", i, row, expected[i])
		}
	}
	for _, m := range []struct {
		row, field int
		wrong      string
	}{
		{0, 4, "0"}, {1, 1, "0"}, {2, 3, strconv.FormatUint(1<<63, 10)},
		{3, 2, strconv.FormatUint(1<<31, 10)}, {4, 3, strconv.FormatUint((1<<63)+(1<<32), 10)},
		{7, 2, strconv.FormatUint((1<<31)+1, 10)},
	} {
		if strings.Split(rows[m.row], ":")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted %q", m.row, m.field, m.wrong)
		}
	}
	log.Print("five native and ten Lean mantissa fixtures passed, rejecting six wrong observations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
