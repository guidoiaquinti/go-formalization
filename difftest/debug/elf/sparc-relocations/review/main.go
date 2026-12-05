package main

import (
	"debug/elf"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type example struct {
	index int64
	want  string
}

func main() {
	cases := []example{
		{0, "R_SPARC_NONE"},
		{8, "R_SPARC_WDISP22"},
		{18, "R_SPARC_WPLT30"},
		{23, "R_SPARC_UA32"},
		{32, "R_SPARC_64"},
		{33, "R_SPARC_OLO10"},
		{41, "R_SPARC_WDISP19"},
		{42, "R_SPARC_GLOB_JMP"},
		{46, "R_SPARC_DISP64"},
		{53, "R_SPARC_REGISTER"},
		{54, "R_SPARC_UA64"},
		{55, "R_SPARC_UA16"},
		{56, "R_SPARC_UA16+1"},
		{65, "R_SPARC_UA16+10"},
		{65536, "R_SPARC_UA16+65481"},
		{-1, "R_SPARC_UA16+4294967240"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{(1 << 32) + 56, "R_SPARC_UA16+1"},
			example{-(1 << 32) + 33, "R_SPARC_OLO10"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got := elf.R_SPARC(c.index).String(); got != c.want {
			log.Fatalf("Go R_SPARC(%d).String() = %q, want %q", c.index, got, c.want)
		}
		fmt.Fprintln(&input, c.index)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-sparc-relocations", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want {
			log.Fatalf("Lean R_SPARC(%d).String() = %q, want %q", c.index, got, c.want)
		}
	}
	fmt.Printf("%d independent SPARC enum String controls passed\n", len(cases))
}
