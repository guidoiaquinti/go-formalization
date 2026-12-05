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
		{0, "R_ARM_NONE"},
		{28, "R_ARM_CALL"},
		{135, "R_ARM_THM_ALU_ABS_G3"},
		{136, "R_ARM_THM_ALU_ABS_G3+1"},
		{159, "R_ARM_THM_ALU_ABS_G3+24"},
		{160, "R_ARM_IRELATIVE"},
		{161, "R_ARM_IRELATIVE+1"},
		{248, "R_ARM_IRELATIVE+88"},
		{249, "R_ARM_RXPC25"},
		{255, "R_ARM_RBASE"},
		{256, "R_ARM_RBASE+1"},
		{65536, "R_ARM_RBASE+65281"},
		{-1, "R_ARM_RBASE+4294967040"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases,
			example{(1 << 32) + 28, "R_ARM_CALL"},
			example{-(1 << 32) + 160, "R_ARM_IRELATIVE"})
	}
	var input strings.Builder
	for _, c := range cases {
		if got := elf.R_ARM(c.index).String(); got != c.want {
			log.Fatalf("Go R_ARM(%d).String() = %q, want %q", c.index, got, c.want)
		}
		if got, want := elf.R_ARM(c.index).GoString(), "elf."+c.want; got != want {
			log.Fatalf("Go R_ARM(%d).GoString() = %q, want %q", c.index, got, want)
		}
		fmt.Fprintln(&input, c.index, 1)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-arm-relocations", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want+"|elf."+c.want {
			log.Fatalf("Lean R_ARM(%d) = %q, want %q", c.index, got, c.want+"|elf."+c.want)
		}
	}
}
