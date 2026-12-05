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
		{0, "R_ALPHA_NONE"},
		{14, "R_ALPHA_OP_PSUB"},
		{23, "R_ALPHA_IMMED_LO32"},
		{26, "R_ALPHA_JMP_SLOT"},
		{27, "R_ALPHA_RELATIVE"},
		{28, "R_ALPHA_RELATIVE+1"},
		{65535, "R_ALPHA_RELATIVE+65508"},
		{-1, "R_ALPHA_RELATIVE+4294967268"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases, example{1<<32 + 23, "R_ALPHA_IMMED_LO32"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got := elf.R_ALPHA(c.index).String(); got != c.want {
			log.Fatalf("Go Alpha relocation %d = %q, want %q", c.index, got, c.want)
		}
		if got, want := elf.R_ALPHA(c.index).GoString(), "elf."+c.want; got != want {
			log.Fatalf("Go Alpha relocation %d GoString = %q, want %q", c.index, got, want)
		}
		fmt.Fprintln(&input, c.index, 1)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-alpha-relocations", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want+"|elf."+c.want {
			log.Fatalf("Lean Alpha relocation %d = %q, want %q", c.index, got, c.want+"|elf."+c.want)
		}
	}
	fmt.Printf("Go and Lean passed %d independent Alpha enum controls\n", len(cases))
}
