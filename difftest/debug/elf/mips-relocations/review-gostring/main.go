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
		{0, "R_MIPS_NONE"},
		{12, "R_MIPS_GPREL32"},
		{13, "R_MIPS_GPREL32+1"},
		{15, "R_MIPS_GPREL32+3"},
		{16, "R_MIPS_SHIFT5"},
		{34, "R_MIPS_ADD_IMMEDIATE"},
		{50, "R_MIPS_TLS_TPREL_LO16"},
		{51, "R_MIPS_TLS_TPREL_LO16+1"},
		{247, "R_MIPS_TLS_TPREL_LO16+197"},
		{248, "R_MIPS_PC32"},
		{249, "R_MIPS_PC32+1"},
		{-1, "R_MIPS_PC32+4294967047"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{(1 << 32) + 15, "R_MIPS_GPREL32+3"},
			example{-(1 << 32) + 248, "R_MIPS_PC32"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got, want := elf.R_MIPS(c.index).GoString(), "elf."+c.want; got != want {
			log.Fatalf("Go R_MIPS(%d).GoString() = %q, want %q", c.index, got, want)
		}
		fmt.Fprintln(&input, c.index, 1)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-mips-relocations", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want+"|elf."+c.want {
			log.Fatalf("Lean paired R_MIPS(%d) = %q, want %q", c.index, got, c.want+"|elf."+c.want)
		}
	}
	fmt.Printf("%d independent MIPS enum GoString controls passed\n", len(cases))
}
