package main

import (
	"fmt"
	"log"
	"math"
	"math/big"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type writer struct {
	strings.Builder
	width, precision, flags int
}

func (w *writer) Width() (int, bool)     { return max(0, w.width), w.width >= 0 }
func (w *writer) Precision() (int, bool) { return max(0, w.precision), w.precision >= 0 }
func (w *writer) Flag(f int) bool {
	switch f {
	case '+':
		return w.flags&1 != 0
	case ' ':
		return w.flags&2 != 0
	case '-':
		return w.flags&4 != 0
	case '0':
		return w.flags&8 != 0
	}
	return false
}

func main() {
	rows := []struct {
		kind, negative, magnitude, scale int
		verb                             rune
		width, precision, flags          int
		want                             string
	}{
		{0, 1, 0, 0, 'v', 5, -1, 8, "-0000"},
		{2, 0, 0, 0, 'f', 6, -1, 11, "   Inf"},
		{1, 0, 65, -4, 'F', 12, -1, 5, "+4.062500   "},
		{1, 0, 65, -4, 'x', 13, 0, 13, "+" + strings.Repeat("0", 5) + "0x1p+02"},
		{1, 0, 65, -4, 'π', 47, 13, 15, "%!π(*big.Float=4.0625)"},
		{1, 0, 65, -4, 'G', 0, 0, 0, "4"},
		{1, 0, 65, -4, 'E', 0, -1, 0, "4.062500E+00"},
		{2, 1, 0, 0, 'f', 8, -1, 6, "-Inf    "},
	}
	var input strings.Builder
	for _, c := range rows {
		x := new(big.Float).SetPrec(64)
		sign := 1 - 2*c.negative
		switch c.kind {
		case 0:
			x.SetFloat64(math.Copysign(0, float64(sign)))
		case 1:
			x.SetInt64(int64(sign*c.magnitude)).SetMantExp(x, c.scale)
		case 2:
			x.SetInf(c.negative != 0)
		}
		s := &writer{width: c.width, precision: c.precision, flags: c.flags}
		x.Format(s, c.verb)
		if got := s.String(); got != c.want {
			log.Fatalf("Go verb %c got %q, want %q", c.verb, got, c.want)
		}
		fmt.Fprintln(&input, c.kind, c.negative, c.magnitude, c.scale, 64, 0, c.verb, c.width, c.precision, c.flags)
	}
	count := 0
	for i, got := range check.LeanRows("godiff-math-big-float-formatter", len(rows), strings.NewReader(input.String())) {
		if got != rows[i].want {
			count++
			fmt.Printf("row %d verb %c: got %q, want %q\n", i+1, rows[i].verb, got, rows[i].want)
		}
	}
	fmt.Printf("%d literal Float formatter fixtures, %d mismatches\n", len(rows), count)
	if count != 0 {
		os.Exit(1)
	}
}
