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
		{7, "R_MIPS_GPREL16"},
		{12, "R_MIPS_GPREL32"},
		{13, "R_MIPS_GPREL32+1"},
		{15, "R_MIPS_GPREL32+3"},
		{16, "R_MIPS_SHIFT5"},
		{29, "R_MIPS_HIGHEST"},
		{34, "R_MIPS_ADD_IMMEDIATE"},
		{50, "R_MIPS_TLS_TPREL_LO16"},
		{51, "R_MIPS_TLS_TPREL_LO16+1"},
		{100, "R_MIPS_TLS_TPREL_LO16+50"},
		{247, "R_MIPS_TLS_TPREL_LO16+197"},
		{248, "R_MIPS_PC32"},
		{249, "R_MIPS_PC32+1"},
		{65536, "R_MIPS_PC32+65288"},
		{-1, "R_MIPS_PC32+4294967047"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{(1 << 32) + 15, "R_MIPS_GPREL32+3"},
			example{-(1 << 32) + 248, "R_MIPS_PC32"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got := elf.R_MIPS(c.index).String(); got != c.want {
			log.Fatalf("Go R_MIPS(%d).String() = %q, want %q", c.index, got, c.want)
		}
		fmt.Fprintln(&input, c.index)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-mips-relocations", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want {
			log.Fatalf("Lean R_MIPS(%d).String() = %q, want %q", c.index, got, c.want)
		}
	}
	fmt.Printf("%d independent MIPS enum String controls passed\n", len(cases))
}
