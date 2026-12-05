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
		{6, "R_390_GOT12"},
		{18, "R_390_PLT16DBL"},
		{23, "R_390_PC64"},
		{32, "R_390_GOTPLT64"},
		{33, "R_390_GOTPLTENT"},
		{37, "R_390_TLS_LOAD"},
		{42, "R_390_TLS_GOTIE12"},
		{49, "R_390_TLS_IEENT"},
		{56, "R_390_TLS_TPOFF"},
		{59, "R_390_GOTPLT20"},
		{60, "R_390_TLS_GOTIE20"},
		{61, "R_390_TLS_GOTIE20+1"},
		{70, "R_390_TLS_GOTIE20+10"},
		{65536, "R_390_TLS_GOTIE20+65476"},
		{-1, "R_390_TLS_GOTIE20+4294967235"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{(1 << 32) + 61, "R_390_TLS_GOTIE20+1"},
			example{-(1 << 32) + 33, "R_390_GOTPLTENT"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got := elf.R_390(c.index).String(); got != c.want {
			log.Fatalf("Go R_390(%d).String() = %q, want %q", c.index, got, c.want)
		}
		fmt.Fprintln(&input, c.index)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-s390-relocations", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want {
			log.Fatalf("Lean R_390(%d).String() = %q, want %q", c.index, got, c.want)
		}
	}
	fmt.Printf("%d independent S/390 enum String controls passed\n", len(cases))
}
