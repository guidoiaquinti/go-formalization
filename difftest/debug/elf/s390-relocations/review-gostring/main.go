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
		{0, "R_390_NONE"},
		{17, "R_390_PC16DBL"},
		{33, "R_390_GOTPLTENT"},
		{55, "R_390_TLS_DTPOFF"},
		{60, "R_390_TLS_GOTIE20"},
		{61, "R_390_TLS_GOTIE20+1"},
		{160, "R_390_TLS_GOTIE20+100"},
		{-1, "R_390_TLS_GOTIE20+4294967235"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{(1 << 32) + 60, "R_390_TLS_GOTIE20"},
			example{-(1 << 32) + 61, "R_390_TLS_GOTIE20+1"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got, want := elf.R_390(c.index).GoString(), "elf."+c.want; got != want {
			log.Fatalf("Go R_390(%d).GoString() = %q, want %q", c.index, got, want)
		}
		fmt.Fprintln(&input, c.index, 1)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-s390-relocations", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want+"|elf."+c.want {
			log.Fatalf("Lean paired R_390(%d) = %q, want %q", c.index, got, c.want+"|elf."+c.want)
		}
	}
	fmt.Printf("%d independent S/390 enum GoString controls passed\n", len(cases))
}
