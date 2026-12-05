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
	"NONE", "32", "64", "RELATIVE", "COPY", "JUMP_SLOT", "TLS_DTPMOD32",
	"TLS_DTPMOD64", "TLS_DTPREL32", "TLS_DTPREL64", "TLS_TPREL32", "TLS_TPREL64",
}

var extendedSuffixes = [...]string{
	"BRANCH", "JAL", "CALL", "CALL_PLT", "GOT_HI20", "TLS_GOT_HI20", "TLS_GD_HI20",
	"PCREL_HI20", "PCREL_LO12_I", "PCREL_LO12_S", "HI20", "LO12_I", "LO12_S", "TPREL_HI20",
	"TPREL_LO12_I", "TPREL_LO12_S", "TPREL_ADD", "ADD8", "ADD16", "ADD32", "ADD64",
	"SUB8", "SUB16", "SUB32", "SUB64", "GNU_VTINHERIT", "GNU_VTENTRY", "ALIGN",
	"RVC_BRANCH", "RVC_JUMP", "RVC_LUI", "GPREL_I", "GPREL_S", "TPREL_I", "TPREL_S",
	"RELAX", "SUB6", "SET6", "SET8", "SET16", "SET32", "32_PCREL",
}

func expected(index int) string {
	n := uint32(index)
	switch {
	case n >= 58:
		return "R_RISCV_32_PCREL+" + strconv.FormatUint(uint64(n-57), 10)
	case n >= 16:
		return "R_RISCV_" + extendedSuffixes[n-16]
	case n >= 12:
		return "R_RISCV_TLS_TPREL64+" + strconv.FormatUint(uint64(n-11), 10)
	default:
		return "R_RISCV_" + coreSuffixes[n]
	}
}

func main() {
	indexes := make([]int, 0, 116545)
	for index := range 1 << 16 {
		indexes = append(indexes, index)
	}
	indexes = append(indexes, math.MinInt, math.MaxInt, -65536, -257, -1, 65536)
	if strconv.IntSize == 64 {
		for _, x := range []int64{-(1 << 32), 1 << 32, (1 << 32) + 57} {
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
		relocation := elf.R_RISCV(index)
		plain := expected(index)
		if got := relocation.String(); got != plain {
			log.Fatalf("Go R_RISCV(%d).String() = %q, want %q", index, got, plain)
		}
		qualified := "elf." + plain
		if got := relocation.GoString(); got != qualified {
			log.Fatalf("Go R_RISCV(%d).GoString() = %q, want %q", index, got, qualified)
		}
		want[i] = plain + "|" + qualified
	}
	for i, got := range check.LeanRows("godiff-debug-elf-riscv-relocations", len(indexes), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("Lean R_RISCV(%d) = %q, want %q", indexes[i], got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean RISC-V relocation enum cases per method agreed with the range specification\n", len(indexes))
}
