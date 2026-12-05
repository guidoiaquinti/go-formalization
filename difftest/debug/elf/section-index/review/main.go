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
		{0, "SHN_UNDEF"},
		{65279, "SHN_UNDEF+65279"},
		{65280, "SHN_LOPROC"},
		{65311, "SHN_LOPROC+31"},
		{65312, "SHN_LOOS"},
		{65343, "SHN_LOOS+31"},
		{65521, "SHN_ABS"},
		{65522, "SHN_COMMON"},
		{65534, "SHN_COMMON+12"},
		{65535, "SHN_XINDEX"},
		{65536, "SHN_XINDEX+1"},
		{-1, "SHN_XINDEX+4294901760"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{1 << 32, "SHN_UNDEF"},
			example{(1 << 32) + 65312, "SHN_LOOS"},
			example{-(1 << 32) + 65535, "SHN_XINDEX"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got := elf.SectionIndex(c.index).String(); got != c.want {
			log.Fatalf("Go SectionIndex(%d).String() = %q, want %q", c.index, got, c.want)
		}
		if got, want := elf.SectionIndex(c.index).GoString(), "elf."+c.want; got != want {
			log.Fatalf("Go SectionIndex(%d).GoString() = %q, want %q", c.index, got, want)
		}
		fmt.Fprintln(&input, c.index)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-section-index", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want+"|elf."+c.want {
			log.Fatalf("Lean SectionIndex(%d) = %q, want %q", c.index, got, c.want+"|elf."+c.want)
		}
	}
}
