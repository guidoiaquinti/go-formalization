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
		{0, "R_PPC64_NONE"},
		{17, "R_PPC64_GOT16_HA"},
		{18, "R_PPC64_GOT16_HA+1"},
		{19, "R_PPC64_COPY"},
		{22, "R_PPC64_RELATIVE"},
		{23, "R_PPC64_RELATIVE+1"},
		{24, "R_PPC64_UADDR32"},
		{31, "R_PPC64_PLT16_HA"},
		{32, "R_PPC64_PLT16_HA+1"},
		{33, "R_PPC64_SECTOFF"},
		{124, "R_PPC64_REL24_P9NOTOC"},
		{127, "R_PPC64_REL24_P9NOTOC+3"},
		{128, "R_PPC64_D34"},
		{151, "R_PPC64_GOT_DTPREL_PCREL34"},
		{152, "R_PPC64_GOT_DTPREL_PCREL34+1"},
		{239, "R_PPC64_GOT_DTPREL_PCREL34+88"},
		{240, "R_PPC64_REL16_HIGH"},
		{254, "R_PPC64_GNU_VTENTRY"},
		{255, "R_PPC64_GNU_VTENTRY+1"},
		{-1, "R_PPC64_GNU_VTENTRY+4294967041"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{(1 << 32) + 32, "R_PPC64_PLT16_HA+1"},
			example{-(1 << 32) + 128, "R_PPC64_D34"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got, want := elf.R_PPC64(c.index).GoString(), "elf."+c.want; got != want {
			log.Fatalf("Go R_PPC64(%d).GoString() = %q, want %q", c.index, got, want)
		}
		fmt.Fprintln(&input, c.index, 1)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-ppc64-relocations", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want+"|elf."+c.want {
			log.Fatalf("Lean paired R_PPC64(%d) = %q, want %q", c.index, got, c.want+"|elf."+c.want)
		}
	}
	fmt.Printf("%d independent PowerPC64 enum GoString controls passed\n", len(cases))
}
