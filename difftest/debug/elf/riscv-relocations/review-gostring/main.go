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
		{11, "R_RISCV_TLS_TPREL64"},
		{12, "R_RISCV_TLS_TPREL64+1"},
		{15, "R_RISCV_TLS_TPREL64+4"},
		{16, "R_RISCV_BRANCH"},
		{24, "R_RISCV_PCREL_LO12_I"},
		{25, "R_RISCV_PCREL_LO12_S"},
		{57, "R_RISCV_32_PCREL"},
		{58, "R_RISCV_32_PCREL+1"},
		{157, "R_RISCV_32_PCREL+100"},
		{-1, "R_RISCV_32_PCREL+4294967238"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{(1 << 32) + 15, "R_RISCV_TLS_TPREL64+4"},
			example{-(1 << 32) + 57, "R_RISCV_32_PCREL"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got, want := elf.R_RISCV(c.index).GoString(), "elf."+c.want; got != want {
			log.Fatalf("Go R_RISCV(%d).GoString() = %q, want %q", c.index, got, want)
		}
		fmt.Fprintln(&input, c.index, 1)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-riscv-relocations", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want+"|elf."+c.want {
			log.Fatalf("Lean paired R_RISCV(%d) = %q, want %q", c.index, got, c.want+"|elf."+c.want)
		}
	}
	fmt.Printf("%d independent RISC-V enum GoString controls passed\n", len(cases))
}
