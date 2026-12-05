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
		{0, "R_PPC_NONE"},
		{21, "R_PPC_JMP_SLOT"},
		{36, "R_PPC_SECTOFF_HA"},
		{37, "R_PPC_SECTOFF_HA+1"},
		{66, "R_PPC_SECTOFF_HA+30"},
		{67, "R_PPC_TLS"},
		{90, "R_PPC_GOT_TPREL16_HA"},
		{91, "R_PPC_GOT_TPREL16_HA+1"},
		{100, "R_PPC_GOT_TPREL16_HA+10"},
		{101, "R_PPC_EMB_NADDR32"},
		{116, "R_PPC_EMB_RELSDA"},
		{117, "R_PPC_EMB_RELSDA+1"},
		{-1, "R_PPC_EMB_RELSDA+4294967179"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{(1 << 32) + 37, "R_PPC_SECTOFF_HA+1"},
			example{-(1 << 32) + 101, "R_PPC_EMB_NADDR32"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got, want := elf.R_PPC(c.index).GoString(), "elf."+c.name; got != want {
			log.Fatalf("Go R_PPC(%d).GoString() = %q, want %q", c.index, got, want)
		}
		fmt.Fprintln(&input, c.index, 1)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-ppc-relocations", len(cases), strings.NewReader(input.String())) {
		c := cases[i]
		if want := c.name + "|elf." + c.name; got != want {
			log.Fatalf("Lean R_PPC(%d) paired output = %q, want %q", c.index, got, want)
		}
	}
	fmt.Printf("%d independent R_PPC.GoString controls passed in Go and Lean\n", len(cases))
}
