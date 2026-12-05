package main

import (
	"debug/elf"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var coreSuffixes = [...]string{
	"NONE", "16", "32", "REL32", "26", "HI16", "LO16", "GPREL16",
	"LITERAL", "GOT16", "PC16", "CALL16", "GPREL32",
}

var extendedSuffixes = [...]string{
	"SHIFT5", "SHIFT6", "64", "GOT_DISP", "GOT_PAGE", "GOT_OFST",
	"GOT_HI16", "GOT_LO16", "SUB", "INSERT_A", "INSERT_B", "DELETE", "HIGHER", "HIGHEST",
	"CALL_HI16", "CALL_LO16", "SCN_DISP", "REL16", "ADD_IMMEDIATE", "PJUMP", "RELGOT",
	"JALR", "TLS_DTPMOD32", "TLS_DTPREL32", "TLS_DTPMOD64", "TLS_DTPREL64", "TLS_GD",
	"TLS_LDM", "TLS_DTPREL_HI16", "TLS_DTPREL_LO16", "TLS_GOTTPREL", "TLS_TPREL32",
	"TLS_TPREL64", "TLS_TPREL_HI16", "TLS_TPREL_LO16",
}

func expected(index int) string {
	n := uint32(index)
	switch {
	case n >= 249:
		return "R_MIPS_PC32+" + strconv.FormatUint(uint64(n-248), 10)
	case n == 248:
		return "R_MIPS_PC32"
	case n >= 51:
		return "R_MIPS_TLS_TPREL_LO16+" + strconv.FormatUint(uint64(n-50), 10)
	case n >= 16:
		return "R_MIPS_" + extendedSuffixes[n-16]
	case n >= 13:
		return "R_MIPS_GPREL32+" + strconv.FormatUint(uint64(n-12), 10)
	default:
		return "R_MIPS_" + coreSuffixes[n]
	}
}

func main() {
	indexes := make([]int, 0, 116545)
	for index := range 1 << 16 {
		indexes = append(indexes, index)
	}
	indexes = append(indexes, math.MinInt, math.MaxInt, -65536, -257, -1, 65536)
	if strconv.IntSize == 64 {
		for _, x := range []int64{-(1 << 32), 1 << 32, (1 << 32) + 248} {
			indexes = append(indexes, int(x))
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			indexes = append(indexes, int(rng.Uint64()))
		}
	}
	var input strings.Builder
	want := make([]string, len(indexes))
	for i, index := range indexes {
		fmt.Fprintln(&input, index, 1)
		relocation := elf.R_MIPS(index)
		plain := expected(index)
		if got := relocation.String(); got != plain {
			log.Fatalf("Go R_MIPS(%d).String() = %q, want %q", index, got, plain)
		}
		qualified := "elf." + plain
		if got := relocation.GoString(); got != qualified {
			log.Fatalf("Go R_MIPS(%d).GoString() = %q, want %q", index, got, qualified)
		}
		want[i] = plain + "|" + qualified
	}
	for i, got := range check.LeanRows("godiff-debug-elf-mips-relocations", len(indexes), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("Lean R_MIPS(%d) = %q, want %q", indexes[i], got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean MIPS relocation enum cases per method agreed with the range specification\n", len(indexes))
}
