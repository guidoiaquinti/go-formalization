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
		{0, "R_PPC_NONE"},
		{18, "R_PPC_PLTREL24"},
		{36, "R_PPC_SECTOFF_HA"},
		{37, "R_PPC_SECTOFF_HA+1"},
		{66, "R_PPC_SECTOFF_HA+30"},
		{67, "R_PPC_TLS"},
		{83, "R_PPC_GOT_TLSLD16"},
		{90, "R_PPC_GOT_TPREL16_HA"},
		{91, "R_PPC_GOT_TPREL16_HA+1"},
		{100, "R_PPC_GOT_TPREL16_HA+10"},
		{101, "R_PPC_EMB_NADDR32"},
		{115, "R_PPC_EMB_BIT_FLD"},
		{116, "R_PPC_EMB_RELSDA"},
		{117, "R_PPC_EMB_RELSDA+1"},
		{65536, "R_PPC_EMB_RELSDA+65420"},
		{-1, "R_PPC_EMB_RELSDA+4294967179"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{(1 << 32) + 37, "R_PPC_SECTOFF_HA+1"},
			example{-(1 << 32) + 101, "R_PPC_EMB_NADDR32"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got := elf.R_PPC(c.index).String(); got != c.want {
			log.Fatalf("Go R_PPC(%d).String() = %q, want %q", c.index, got, c.want)
		}
		fmt.Fprintln(&input, c.index)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-ppc-relocations", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want {
			log.Fatalf("Lean R_PPC(%d).String() = %q, want %q", c.index, got, c.want)
		}
	}
	fmt.Printf("%d independent PowerPC enum String controls passed\n", len(cases))
}
