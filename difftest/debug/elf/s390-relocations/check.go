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
	"NONE", "8", "12", "16", "32", "PC32", "GOT12", "GOT32", "PLT32",
	"COPY", "GLOB_DAT", "JMP_SLOT", "RELATIVE", "GOTOFF", "GOTPC", "GOT16",
	"PC16", "PC16DBL", "PLT16DBL", "PC32DBL", "PLT32DBL", "GOTPCDBL", "64",
	"PC64", "GOT64", "PLT64", "GOTENT", "GOTOFF16", "GOTOFF64", "GOTPLT12",
	"GOTPLT16", "GOTPLT32", "GOTPLT64", "GOTPLTENT", "GOTPLTOFF16", "GOTPLTOFF32",
	"GOTPLTOFF64", "TLS_LOAD", "TLS_GDCALL", "TLS_LDCALL", "TLS_GD32", "TLS_GD64",
	"TLS_GOTIE12", "TLS_GOTIE32", "TLS_GOTIE64", "TLS_LDM32", "TLS_LDM64",
	"TLS_IE32", "TLS_IE64", "TLS_IEENT", "TLS_LE32", "TLS_LE64", "TLS_LDO32",
	"TLS_LDO64", "TLS_DTPMOD", "TLS_DTPOFF", "TLS_TPOFF", "20", "GOT20", "GOTPLT20",
	"TLS_GOTIE20",
}

func expected(index int) string {
	n := uint32(index)
	if n < uint32(len(suffixes)) {
		return "R_390_" + suffixes[n]
	}
	return "R_390_TLS_GOTIE20+" + strconv.FormatUint(uint64(n-60), 10)
}

func main() {
	indexes := make([]int, 0, 116545)
	for index := range 1 << 16 {
		indexes = append(indexes, index)
	}
	indexes = append(indexes, math.MinInt, math.MaxInt, -65536, -257, -1, 65536)
	if strconv.IntSize == 64 {
		for _, x := range []int64{-(1 << 32), 1 << 32, (1 << 32) + 60} {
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
		relocation := elf.R_390(index)
		plain := expected(index)
		if got := relocation.String(); got != plain {
			log.Fatalf("Go R_390(%d).String() = %q, want %q", index, got, plain)
		}
		qualified := "elf." + plain
		if got := relocation.GoString(); got != qualified {
			log.Fatalf("Go R_390(%d).GoString() = %q, want %q", index, got, qualified)
		}
		want[i] = plain + "|" + qualified
	}
	for i, got := range check.LeanRows("godiff-debug-elf-s390-relocations", len(indexes), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("Lean R_390(%d) = %q, want %q", indexes[i], got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean S/390 relocation enum cases per method agreed with the range specification\n", len(indexes))
}
