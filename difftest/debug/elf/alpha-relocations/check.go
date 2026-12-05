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

var suffixes = [...]string{
	"NONE", "REFLONG", "REFQUAD", "GPREL32", "LITERAL", "LITUSE", "GPDISP",
	"BRADDR", "HINT", "SREL16", "SREL32", "SREL64", "OP_PUSH", "OP_STORE",
	"OP_PSUB", "OP_PRSHIFT", "GPVALUE", "GPRELHIGH", "GPRELLOW",
	"IMMED_GP_16", "IMMED_GP_HI32", "IMMED_SCN_HI32", "IMMED_BR_HI32", "IMMED_LO32",
	"COPY", "GLOB_DAT", "JMP_SLOT", "RELATIVE",
}

func expected(index int) string {
	n := uint32(index)
	if n < uint32(len(suffixes)) {
		return "R_ALPHA_" + suffixes[n]
	}
	return "R_ALPHA_RELATIVE+" + strconv.FormatUint(uint64(n-27), 10)
}

func main() {
	indexes := make([]int, 0, 116545)
	for index := range 1 << 16 {
		indexes = append(indexes, index)
	}
	indexes = append(indexes, math.MinInt, math.MaxInt, -65536, -257, -1, 65536)
	if strconv.IntSize == 64 {
		for _, x := range []int64{-(1 << 32), 1 << 32, (1 << 32) + 27} {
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
		relocation := elf.R_ALPHA(index)
		plain := expected(index)
		if got := relocation.String(); got != plain {
			log.Fatalf("Go R_ALPHA(%d).String() = %q, want %q", index, got, plain)
		}
		qualified := "elf." + plain
		if got := relocation.GoString(); got != qualified {
			log.Fatalf("Go R_ALPHA(%d).GoString() = %q, want %q", index, got, qualified)
		}
		want[i] = plain + "|" + qualified
	}
	for i, got := range check.LeanRows("godiff-debug-elf-alpha-relocations", len(indexes), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("Lean R_ALPHA(%d) = %q, want %q", indexes[i], got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean Alpha relocation enum cases per method agreed with the range specification\n", len(indexes))
}
