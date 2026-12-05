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
	name  string
}

func main() {
	cases := []example{
		{0, "R_SPARC_NONE"},
		{33, "R_SPARC_OLO10"},
		{54, "R_SPARC_UA64"},
		{55, "R_SPARC_UA16"},
		{56, "R_SPARC_UA16+1"},
		{78, "R_SPARC_UA16+23"},
		{65536, "R_SPARC_UA16+65481"},
		{-1, "R_SPARC_UA16+4294967240"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{(1 << 32) + 33, "R_SPARC_OLO10"},
			example{-(1 << 32) + 56, "R_SPARC_UA16+1"})
	}

	var input strings.Builder
	for _, c := range cases {
		if got, want := elf.R_SPARC(c.index).GoString(), "elf."+c.name; got != want {
			log.Fatalf("Go R_SPARC(%d).GoString() = %q, want %q", c.index, got, want)
		}
		fmt.Fprintln(&input, c.index, 1)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-sparc-relocations", len(cases), strings.NewReader(input.String())) {
		c := cases[i]
		if want := c.name + "|elf." + c.name; got != want {
			log.Fatalf("Lean R_SPARC(%d) paired output = %q, want %q", c.index, got, want)
		}
	}
	fmt.Printf("%d independent R_SPARC.GoString controls passed in Go and Lean\n", len(cases))
}
