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
		{0, "R_AARCH64_NONE"},
		{21, "R_AARCH64_P32_CALL26"},
		{22, "R_AARCH64_P32_CALL26+1"},
		{24, "R_AARCH64_P32_CALL26+3"},
		{25, "R_AARCH64_P32_GOT_LD_PREL19"},
		{179, "R_AARCH64_P32_TLSDESC_CALL+52"},
		{180, "R_AARCH64_P32_COPY"},
		{255, "R_AARCH64_P32_IRELATIVE+67"},
		{256, "R_AARCH64_NULL"},
		{280, "R_AARCH64_CONDBR19"},
		{281, "R_AARCH64_CONDBR19+1"},
		{282, "R_AARCH64_JUMP26"},
		{299, "R_AARCH64_LDST128_ABS_LO12_NC"},
		{308, "R_AARCH64_LDST128_ABS_LO12_NC+9"},
		{309, "R_AARCH64_GOT_LD_PREL19"},
		{1023, "R_AARCH64_TLSLD_LDST128_DTPREL_LO12_NC+450"},
		{1024, "R_AARCH64_COPY"},
		{1032, "R_AARCH64_IRELATIVE"},
		{1033, "R_AARCH64_IRELATIVE+1"},
		{-1, "R_AARCH64_IRELATIVE+4294966263"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{(1 << 32) + 281, "R_AARCH64_CONDBR19+1"},
			example{-(1 << 32) + 1024, "R_AARCH64_COPY"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got := elf.R_AARCH64(c.index).String(); got != c.want {
			log.Fatalf("Go R_AARCH64(%d).String() = %q, want %q", c.index, got, c.want)
		}
		fmt.Fprintln(&input, c.index)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-aarch64-relocations", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want {
			log.Fatalf("Lean R_AARCH64(%d).String() = %q, want %q", c.index, got, c.want)
		}
	}
	fmt.Printf("%d independent AArch64 enum String controls passed\n", len(cases))
}
