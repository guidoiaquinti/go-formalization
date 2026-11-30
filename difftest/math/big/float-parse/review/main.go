package main

import (
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func state(f *big.Float) string {
	if f == nil {
		return "-"
	}
	return fmt.Sprintf("%s:%d:%d:%d", f.Text('b', 0), f.Prec(), f.Mode(), f.Acc())
}

func observe(f *big.Float, base int, err error) string {
	var diagnostic []string
	if err != nil {
		for _, c := range []byte(err.Error()) {
			diagnostic = append(diagnostic, strconv.Itoa(int(c)))
		}
	}
	return fmt.Sprintf("%d:%s:%s", base, strings.Join(diagnostic, ","), state(f))
}

type fixture struct {
	text             string
	base, prec, mode int
	point            string
}

func main() {
	rows := []fixture{
		{"-Inf", 16, 7, 4, "0::-Inf:7:4:0"},
		{"-", 0, 7, 4, "10:110,117,109,98,101,114,32,104,97,115,32,110,111,32,100,105,103,105,116,115:-"},
		{"-0x_1.8p-2", 0, 4, 0, "16::-12p-5:4:0:0"},
		{"1.25", 10, 2, 0, "10::2p-1:2:0:-1"},
		{"1.25", 10, 2, 1, "10::3p-1:2:1:1"},
		{"-1.25", 10, 2, 4, "10::-3p-1:2:4:-1"},
		{"-0", 0, 0, 5, "10::-0:64:5:0"},
		{"", 0, 7, 0, "0:69,79,70:-"},
	}
	literalCount := len(rows)
	for c := 0; c < 128; c++ {
		for _, base := range []int{0, 10} {
			rows = append(rows, fixture{text: "1" + string(rune(c)), base: base, prec: 4})
		}
	}
	var input strings.Builder
	want := make([]string, len(rows))
	for i, c := range rows {
		fmt.Fprintf(&input, "%d %d %d", c.base, c.prec, c.mode)
		for _, b := range []byte(c.text) {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		z := new(big.Float).SetPrec(uint(c.prec)).SetMode(big.RoundingMode(c.mode))
		f, b, err := z.Parse(c.text, c.base)
		if f != nil && f != z {
			log.Fatalf("Parse %q did not return receiver", c.text)
		}
		parsed := observe(f, b, err)
		if c.point != "" && parsed != c.point {
			log.Fatalf("Go %q base %d returned %q, want %q", c.text, c.base, parsed, c.point)
		}
		f, b, err = big.ParseFloat(c.text, c.base, uint(c.prec), big.RoundingMode(c.mode))
		wrapped := observe(f, b, err)
		if wrapped != parsed {
			log.Fatalf("ParseFloat %q differs from Parse", c.text)
		}
		set := "-"
		if c.base == 0 {
			z = new(big.Float).SetPrec(uint(c.prec)).SetMode(big.RoundingMode(c.mode))
			f, ok := z.SetString(c.text)
			if ok != (f != nil) || (ok && f != z) || ok != (err == nil) {
				log.Fatalf("unexpected SetString presence for %q", c.text)
			}
			set = state(f)
		}
		want[i] = parsed + "|" + wrapped + "|" + set
	}
	fail := 0
	for i, got := range check.LeanRows("godiff-math-big-float-parse", len(rows), strings.NewReader(input.String())) {
		if got != want[i] {
			fmt.Printf("%q base %d got %q want %q\n", rows[i].text, rows[i].base, got, want[i])
			fail++
		}
	}
	fmt.Printf("%d literal outcomes and %d ASCII suffix rows, %d mismatches\n", literalCount, len(rows)-literalCount, fail)
	if fail != 0 {
		os.Exit(1)
	}
}
