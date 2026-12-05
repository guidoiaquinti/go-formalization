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

var suffixBlocks = [...]struct {
	base     uint32
	suffixes []string
}{
	{240, []string{"REL16_HIGH", "REL16_HIGHA", "REL16_HIGHER", "REL16_HIGHERA",
		"REL16_HIGHEST", "REL16_HIGHESTA", "REL16DX_HA", "JMP_IREL",
		"IRELATIVE", "REL16", "REL16_LO", "REL16_HI",
		"REL16_HA", "GNU_VTINHERIT", "GNU_VTENTRY"}},
	{128, []string{"D34", "D34_LO", "D34_HI30", "D34_HA30",
		"PCREL34", "GOT_PCREL34", "PLT_PCREL34", "PLT_PCREL34_NOTOC",
		"ADDR16_HIGHER34", "ADDR16_HIGHERA34", "ADDR16_HIGHEST34", "ADDR16_HIGHESTA34",
		"REL16_HIGHER34", "REL16_HIGHERA34", "REL16_HIGHEST34", "REL16_HIGHESTA34",
		"D28", "PCREL28", "TPREL34", "DTPREL34",
		"GOT_TLSGD_PCREL34", "GOT_TLSLD_PCREL34", "GOT_TPREL_PCREL34", "GOT_DTPREL_PCREL34"}},
	{33, []string{"SECTOFF", "SECTOFF_LO", "SECTOFF_HI", "SECTOFF_HA",
		"REL30", "ADDR64", "ADDR16_HIGHER", "ADDR16_HIGHERA",
		"ADDR16_HIGHEST", "ADDR16_HIGHESTA", "UADDR64", "REL64",
		"PLT64", "PLTREL64", "TOC16", "TOC16_LO",
		"TOC16_HI", "TOC16_HA", "TOC", "PLTGOT16",
		"PLTGOT16_LO", "PLTGOT16_HI", "PLTGOT16_HA", "ADDR16_DS",
		"ADDR16_LO_DS", "GOT16_DS", "GOT16_LO_DS", "PLT16_LO_DS",
		"SECTOFF_DS", "SECTOFF_LO_DS", "TOC16_DS", "TOC16_LO_DS",
		"PLTGOT16_DS", "PLTGOT_LO_DS", "TLS", "DTPMOD64",
		"TPREL16", "TPREL16_LO", "TPREL16_HI", "TPREL16_HA",
		"TPREL64", "DTPREL16", "DTPREL16_LO", "DTPREL16_HI",
		"DTPREL16_HA", "DTPREL64", "GOT_TLSGD16", "GOT_TLSGD16_LO",
		"GOT_TLSGD16_HI", "GOT_TLSGD16_HA", "GOT_TLSLD16", "GOT_TLSLD16_LO",
		"GOT_TLSLD16_HI", "GOT_TLSLD16_HA", "GOT_TPREL16_DS", "GOT_TPREL16_LO_DS",
		"GOT_TPREL16_HI", "GOT_TPREL16_HA", "GOT_DTPREL16_DS", "GOT_DTPREL16_LO_DS",
		"GOT_DTPREL16_HI", "GOT_DTPREL16_HA", "TPREL16_DS", "TPREL16_LO_DS",
		"TPREL16_HIGHER", "TPREL16_HIGHERA", "TPREL16_HIGHEST", "TPREL16_HIGHESTA",
		"DTPREL16_DS", "DTPREL16_LO_DS", "DTPREL16_HIGHER", "DTPREL16_HIGHERA",
		"DTPREL16_HIGHEST", "DTPREL16_HIGHESTA", "TLSGD", "TLSLD",
		"TOCSAVE", "ADDR16_HIGH", "ADDR16_HIGHA", "TPREL16_HIGH",
		"TPREL16_HIGHA", "DTPREL16_HIGH", "DTPREL16_HIGHA", "REL24_NOTOC",
		"ADDR64_LOCAL", "ENTRY", "PLTSEQ", "PLTCALL",
		"PLTSEQ_NOTOC", "PLTCALL_NOTOC", "PCREL_OPT", "REL24_P9NOTOC"}},
	{24, []string{"UADDR32", "UADDR16", "REL32", "PLT32",
		"PLTREL32", "PLT16_LO", "PLT16_HI", "PLT16_HA"}},
	{19, []string{"COPY", "GLOB_DAT", "JMP_SLOT", "RELATIVE"}},
	{0, []string{"NONE", "ADDR32", "ADDR24", "ADDR16",
		"ADDR16_LO", "ADDR16_HI", "ADDR16_HA", "ADDR14",
		"ADDR14_BRTAKEN", "ADDR14_BRNTAKEN", "REL24", "REL14",
		"REL14_BRTAKEN", "REL14_BRNTAKEN", "GOT16", "GOT16_LO",
		"GOT16_HI", "GOT16_HA"}},
}

func expected(index int) string {
	n := uint32(index)
	for _, block := range suffixBlocks {
		if n < block.base {
			continue
		}
		i := n - block.base
		if i < uint32(len(block.suffixes)) {
			return "R_PPC64_" + block.suffixes[i]
		}
		last := uint32(len(block.suffixes) - 1)
		return "R_PPC64_" + block.suffixes[last] + "+" + strconv.FormatUint(uint64(i-last), 10)
	}
	return strconv.FormatUint(uint64(n), 10)
}

func main() {
	indexes := make([]int, 0, 116545)
	for index := range 1 << 16 {
		indexes = append(indexes, index)
	}
	indexes = append(indexes, math.MinInt, math.MaxInt, -65536, -257, -1, 65536)
	if strconv.IntSize == 64 {
		for _, x := range []int64{-(1 << 32), 1 << 32, (1 << 32) + 254} {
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
		relocation := elf.R_PPC64(index)
		plain := expected(index)
		if got := relocation.String(); got != plain {
			log.Fatalf("Go R_PPC64(%d).String() = %q, want %q", index, got, plain)
		}
		qualified := "elf." + plain
		if got := relocation.GoString(); got != qualified {
			log.Fatalf("Go R_PPC64(%d).GoString() = %q, want %q", index, got, qualified)
		}
		want[i] = plain + "|" + qualified
	}
	for i, got := range check.LeanRows("godiff-debug-elf-ppc64-relocations", len(indexes), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("Lean R_PPC64(%d) = %q, want %q", indexes[i], got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean PowerPC64 relocation enum cases per method agreed with the range specification\n", len(indexes))
}
