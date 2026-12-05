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
	"NONE", "8", "16", "32", "DISP8", "DISP16", "DISP32", "WDISP30", "WDISP22",
	"HI22", "22", "13", "LO10", "GOT10", "GOT13", "GOT22", "PC10", "PC22", "WPLT30",
	"COPY", "GLOB_DAT", "JMP_SLOT", "RELATIVE", "UA32", "PLT32", "HIPLT22", "LOPLT10",
	"PCPLT32", "PCPLT22", "PCPLT10", "10", "11", "64", "OLO10", "HH22", "HM10", "LM22",
	"PC_HH22", "PC_HM10", "PC_LM22", "WDISP16", "WDISP19", "GLOB_JMP", "7", "5", "6",
	"DISP64", "PLT64", "HIX22", "LOX10", "H44", "M44", "L44", "REGISTER", "UA64", "UA16",
}

func expected(index int) string {
	n := uint32(index)
	if n < uint32(len(suffixes)) {
		return "R_SPARC_" + suffixes[n]
	}
	return "R_SPARC_UA16+" + strconv.FormatUint(uint64(n-55), 10)
}

func main() {
	indexes := make([]int, 0, 116545)
	for index := range 1 << 16 {
		indexes = append(indexes, index)
	}
	indexes = append(indexes, math.MinInt, math.MaxInt, -65536, -257, -1, 65536)
	if strconv.IntSize == 64 {
		for _, x := range []int64{-(1 << 32), 1 << 32, (1 << 32) + 55} {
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
		relocation := elf.R_SPARC(index)
		plain := expected(index)
		if got := relocation.String(); got != plain {
			log.Fatalf("Go R_SPARC(%d).String() = %q, want %q", index, got, plain)
		}
		qualified := "elf." + plain
		if got := relocation.GoString(); got != qualified {
			log.Fatalf("Go R_SPARC(%d).GoString() = %q, want %q", index, got, qualified)
		}
		want[i] = plain + "|" + qualified
	}
	for i, got := range check.LeanRows("godiff-debug-elf-sparc-relocations", len(indexes), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("Lean R_SPARC(%d) = %q, want %q", indexes[i], got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean SPARC relocation enum cases per method agreed with the range specification\n", len(indexes))
}
