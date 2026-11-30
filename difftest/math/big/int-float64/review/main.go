package main

import (
	"fmt"
	"log"
	"math"
	"math/big"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input    string
	Word     uint64
	Accuracy int
}

func main() {
	midpoint := new(big.Int).Lsh(big.NewInt((1<<54)-1), 970)
	before := new(big.Int).Sub(midpoint, big.NewInt(1))
	cases := []fixture{
		{"0", 0, 0},
		{"9007199254740991", 0x433fffffffffffff, 0},
		{"9007199254740993", 0x4340000000000000, -1},
		{"-9007199254740993", 0xc340000000000000, 1},
		{"9007199254740995", 0x4340000000000002, 1},
		{"4611686018427387904", 0x43d0000000000000, 0},
		{before.String(), 0x7fefffffffffffff, -1},
		{midpoint.String(), 0x7ff0000000000000, 1},
		{"-" + before.String(), 0xffefffffffffffff, 1},
		{"-" + midpoint.String(), 0xfff0000000000000, -1},
	}
	var input strings.Builder
	for i, c := range cases {
		n, ok := new(big.Int).SetString(c.Input, 10)
		if !ok {
			log.Fatal("unreadable independent integer")
		}
		f, a := n.Float64()
		if math.Float64bits(f) != c.Word || int(a) != c.Accuracy {
			log.Fatalf("native fixture %d: bits %#x and accuracy %d", i, math.Float64bits(f), a)
		}
		if n.String() != c.Input {
			log.Fatalf("native fixture %d changed its input", i)
		}
		fmt.Fprintln(&input, c.Input)
	}
	var lowerTies, overflow, exact int
	for i, got := range check.LeanRows("godiff-math-big-int-float64", len(cases), strings.NewReader(input.String())) {
		c := cases[i]
		if want := fmt.Sprintf("%d:%d", c.Word, c.Accuracy); got != want {
			log.Fatalf("Lean fixture %d: got %q, want %q", i, got, want)
		}
		if i == 4 && got != fmt.Sprintf("%d:-1", uint64(0x4340000000000001)) {
			lowerTies++
		}
		if i == 7 && got != fmt.Sprintf("%d:-1", uint64(0x7fefffffffffffff)) {
			overflow++
		}
		if !strings.HasSuffix(got, ":0") {
			exact++
		}
	}
	if lowerTies != 1 || overflow != 1 || exact != 7 {
		log.Fatalf("mutation mismatches %d,%d,%d", lowerTies, overflow, exact)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %d,%d,%d\n", len(cases), lowerTies, overflow, exact)
}
