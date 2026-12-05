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
		{0, "R_LARCH_NONE"},
		{14, "R_LARCH_TLS_DESC64"},
		{15, "R_LARCH_TLS_DESC64+1"},
		{19, "R_LARCH_TLS_DESC64+5"},
		{20, "R_LARCH_MARK_LA"},
		{44, "R_LARCH_SOP_POP_32_S_0_5_10_16_S2"},
		{58, "R_LARCH_GNU_VTENTRY"},
		{59, "R_LARCH_GNU_VTENTRY+1"},
		{63, "R_LARCH_GNU_VTENTRY+5"},
		{64, "R_LARCH_B16"},
		{100, "R_LARCH_RELAX"},
		{110, "R_LARCH_CALL36"},
		{126, "R_LARCH_TLS_DESC_PCREL20_S2"},
		{127, "R_LARCH_TLS_DESC_PCREL20_S2+1"},
		{65536, "R_LARCH_TLS_DESC_PCREL20_S2+65410"},
		{-1, "R_LARCH_TLS_DESC_PCREL20_S2+4294967169"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{(1 << 32) + 19, "R_LARCH_TLS_DESC64+5"},
			example{-(1 << 32) + 126, "R_LARCH_TLS_DESC_PCREL20_S2"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got := elf.R_LARCH(c.index).String(); got != c.want {
			log.Fatalf("Go R_LARCH(%d).String() = %q, want %q", c.index, got, c.want)
		}
		fmt.Fprintln(&input, c.index)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-larch-relocations", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want {
			log.Fatalf("Lean R_LARCH(%d).String() = %q, want %q", c.index, got, c.want)
		}
	}
	fmt.Printf("%d independent LoongArch enum String controls passed\n", len(cases))
}
