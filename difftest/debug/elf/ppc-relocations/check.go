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
	"NONE", "ADDR32", "ADDR24", "ADDR16", "ADDR16_LO", "ADDR16_HI", "ADDR16_HA",
	"ADDR14", "ADDR14_BRTAKEN", "ADDR14_BRNTAKEN", "REL24", "REL14", "REL14_BRTAKEN",
	"REL14_BRNTAKEN", "GOT16", "GOT16_LO", "GOT16_HI", "GOT16_HA", "PLTREL24", "COPY",
	"GLOB_DAT", "JMP_SLOT", "RELATIVE", "LOCAL24PC", "UADDR32", "UADDR16", "REL32",
	"PLT32", "PLTREL32", "PLT16_LO", "PLT16_HI", "PLT16_HA", "SDAREL16", "SECTOFF",
	"SECTOFF_LO", "SECTOFF_HI", "SECTOFF_HA",
}

var tlsSuffixes = [...]string{
	"TLS", "DTPMOD32", "TPREL16", "TPREL16_LO", "TPREL16_HI", "TPREL16_HA", "TPREL32",
	"DTPREL16", "DTPREL16_LO", "DTPREL16_HI", "DTPREL16_HA", "DTPREL32",
	"GOT_TLSGD16", "GOT_TLSGD16_LO", "GOT_TLSGD16_HI", "GOT_TLSGD16_HA", "GOT_TLSLD16",
	"GOT_TLSLD16_LO", "GOT_TLSLD16_HI", "GOT_TLSLD16_HA",
	"GOT_TPREL16", "GOT_TPREL16_LO", "GOT_TPREL16_HI", "GOT_TPREL16_HA",
}

var embeddedSuffixes = [...]string{
	"EMB_NADDR32", "EMB_NADDR16", "EMB_NADDR16_LO", "EMB_NADDR16_HI", "EMB_NADDR16_HA",
	"EMB_SDAI16", "EMB_SDA2I16", "EMB_SDA2REL", "EMB_SDA21", "EMB_MRKREF",
	"EMB_RELSEC16", "EMB_RELST_LO", "EMB_RELST_HI", "EMB_RELST_HA", "EMB_BIT_FLD", "EMB_RELSDA",
}

func expected(index int) string {
	n := uint32(index)
	switch {
	case n >= 117:
		return "R_PPC_EMB_RELSDA+" + strconv.FormatUint(uint64(n-116), 10)
	case n >= 101:
		return "R_PPC_" + embeddedSuffixes[n-101]
	case n >= 91:
		return "R_PPC_GOT_TPREL16_HA+" + strconv.FormatUint(uint64(n-90), 10)
	case n >= 67:
		return "R_PPC_" + tlsSuffixes[n-67]
	case n >= 37:
		return "R_PPC_SECTOFF_HA+" + strconv.FormatUint(uint64(n-36), 10)
	default:
		return "R_PPC_" + coreSuffixes[n]
	}
}

func main() {
	indexes := make([]int, 0, 116545)
	for index := range 1 << 16 {
		indexes = append(indexes, index)
	}
	indexes = append(indexes, math.MinInt, math.MaxInt, -65536, -257, -1, 65536)
	if strconv.IntSize == 64 {
		for _, x := range []int64{-(1 << 32), 1 << 32, (1 << 32) + 116} {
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
		relocation := elf.R_PPC(index)
		plain := expected(index)
		if got := relocation.String(); got != plain {
			log.Fatalf("Go R_PPC(%d).String() = %q, want %q", index, got, plain)
		}
		qualified := "elf." + plain
		if got := relocation.GoString(); got != qualified {
			log.Fatalf("Go R_PPC(%d).GoString() = %q, want %q", index, got, qualified)
		}
		want[i] = plain + "|" + qualified
	}
	for i, got := range check.LeanRows("godiff-debug-elf-ppc-relocations", len(indexes), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("Lean R_PPC(%d) = %q, want %q", indexes[i], got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean PowerPC relocation enum cases per method agreed with the range specification\n", len(indexes))
}
