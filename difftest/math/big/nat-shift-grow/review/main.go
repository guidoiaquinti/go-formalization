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
	Z, X, Want                                     string
	Capacity, Length, Nil, N, Shift, I, Bit, Alias int
}

func main() {
	const w = strconv.IntSize
	// Pack the independently specified word windows. No shifts or bit
	// operations on the source are used to derive expected windows.
	window := func(words ...int64) string {
		wordBase := new(big.Int).Lsh(big.NewInt(1), w)
		out := new(big.Int)
		for i := len(words) - 1; i >= 0; i-- {
			out.Mul(out, wordBase)
			out.Add(out, big.NewInt(words[i]))
		}
		return out.String()
	}
	wire := func(length, cap, nilBit, reused int, result, old string) string {
		return fmt.Sprintf("%d:%d:%d:%d:%s:%s", length, cap, nilBit, reused, result, old)
	}
	kept := func(length, cap int, words ...int64) string {
		stored := window(words...)
		return wire(length, cap, 0, 1, stored, stored)
	}
	triple := func(l, r, b string) string { return l + "|" + r + "|" + b }
	copyTwo := wire(2, 6, 0, 0, window(1, 1), "0")
	cases := []fixture{
		{window(7, 9), "1", triple(kept(1, 2, 2, 0), kept(0, 2, 0, 9), kept(2, 2, 1, 1)), 2, 1, 0, 1, 1, w, 1, 0},
		{window(3, 9), "3", triple(kept(1, 2, 3, 9), kept(1, 2, 3, 9), kept(1, 2, 2, 9)), 2, 1, 0, 1, 0, 0, 0, 1},
		{window(3, 9), "3", triple(kept(1, 2, 3, 0), kept(1, 2, 3, 9), kept(1, 2, 3, 9)), 2, 0, 0, 1, 0, 2 * w, 0, 1},
		{window(5, 6, 7), window(1, 1), triple(wire(3, 8, 0, 0, window(0, 1, 1), window(5, 6, 7)), kept(1, 3, 1, 6, 7), kept(1, 3, 1, 0, 7)), 3, 3, 0, 2, w, w, 0, 0},
		{"0", "0", triple(wire(0, 0, 1, 1, "0", "0"), wire(0, 0, 1, 1, "0", "0"), "panic:set bit is not 0 or 1"), 0, 0, 1, 0, w, 1, 2, 0},
		{window(11, 13, 17, 19), "1", triple(kept(3, 4, 0, 0, 1, 0), kept(0, 4, 11, 13, 17, 19), kept(4, 4, 1, 0, 0, 1)), 4, 2, 0, 1, 2 * w, 3 * w, 1, 0},
		{"0", "0", triple(kept(0, 0), kept(0, 0), wire(1, 1, 0, 0, "1", "0")), 0, 0, 0, 0, 0, 0, 1, 0},
		{"0", window(1, 1), triple(copyTwo, copyTwo, copyTwo), 0, 0, 1, 2, 0, 3 * w, 0, 0},
	}
	f, err := os.CreateTemp("", "nat-shift-grow-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, w, c.Z, c.Capacity, c.Length, c.Nil, c.X, c.N, c.Shift, c.I, c.Bit, c.Alias)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_SHIFT_GROW", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatShiftGrow", "difftest/math/big/nat-shift-grow/testdata/shift_test.go"))
	rows := check.LeanRows("godiff-math-big-nat-shift-grow", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, kept(1, 2, 2, 9)}, {0, 1, kept(1, 2, 0, 9)},
		{1, 0, kept(1, 2, 3, 0)}, {2, 0, kept(1, 2, 3, 9)},
		{3, 0, kept(3, 3, 0, 1, 1)}, {3, 2, kept(2, 3, 1, 0, 7)},
		{4, 2, "panic:invalid bit"}, {5, 1, kept(0, 4, 0, 0, 0, 0)},
		{5, 2, kept(4, 4, 1, 13, 17, 1)}, {6, 2, kept(1, 0)}, {7, 2, wire(0, 0, 1, 1, "0", "0")},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d operation %d accepted incorrect state", m.row, m.col)
		}
	}
	fmt.Println("Eight pinned Go and Lean shift and bit fixtures reject eleven incorrect observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
