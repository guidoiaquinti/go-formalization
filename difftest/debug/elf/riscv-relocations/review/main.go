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
		{0, "R_RISCV_NONE"},
		{5, "R_RISCV_JUMP_SLOT"},
		{11, "R_RISCV_TLS_TPREL64"},
		{12, "R_RISCV_TLS_TPREL64+1"},
		{14, "R_RISCV_TLS_TPREL64+3"},
		{15, "R_RISCV_TLS_TPREL64+4"},
		{16, "R_RISCV_BRANCH"},
		{24, "R_RISCV_PCREL_LO12_I"},
		{25, "R_RISCV_PCREL_LO12_S"},
		{42, "R_RISCV_GNU_VTENTRY"},
		{51, "R_RISCV_RELAX"},
		{56, "R_RISCV_SET32"},
		{57, "R_RISCV_32_PCREL"},
		{58, "R_RISCV_32_PCREL+1"},
		{65536, "R_RISCV_32_PCREL+65479"},
		{-1, "R_RISCV_32_PCREL+4294967238"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{(1 << 32) + 15, "R_RISCV_TLS_TPREL64+4"},
			example{-(1 << 32) + 57, "R_RISCV_32_PCREL"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got := elf.R_RISCV(c.index).String(); got != c.want {
			log.Fatalf("Go R_RISCV(%d).String() = %q, want %q", c.index, got, c.want)
		}
		fmt.Fprintln(&input, c.index)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-riscv-relocations", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want {
			log.Fatalf("Lean R_RISCV(%d).String() = %q, want %q", c.index, got, c.want)
		}
	}
	fmt.Printf("%d independent RISC-V enum String controls passed\n", len(cases))
}
