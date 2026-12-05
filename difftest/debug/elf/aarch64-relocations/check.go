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
	{1024, []string{"COPY", "GLOB_DAT", "JUMP_SLOT", "RELATIVE",
		"TLS_DTPMOD64", "TLS_DTPREL64", "TLS_TPREL64", "TLSDESC",
		"IRELATIVE"}},
	{560, []string{"TLSDESC_LD_PREL19", "TLSDESC_ADR_PREL21", "TLSDESC_ADR_PAGE21", "TLSDESC_LD64_LO12_NC",
		"TLSDESC_ADD_LO12_NC", "TLSDESC_OFF_G1", "TLSDESC_OFF_G0_NC", "TLSDESC_LDR",
		"TLSDESC_ADD", "TLSDESC_CALL", "TLSLE_LDST128_TPREL_LO12", "TLSLE_LDST128_TPREL_LO12_NC",
		"TLSLD_LDST128_DTPREL_LO12", "TLSLD_LDST128_DTPREL_LO12_NC"}},
	{539, []string{"TLSIE_MOVW_GOTTPREL_G1", "TLSIE_MOVW_GOTTPREL_G0_NC", "TLSIE_ADR_GOTTPREL_PAGE21", "TLSIE_LD64_GOTTPREL_LO12_NC",
		"TLSIE_LD_GOTTPREL_PREL19", "TLSLE_MOVW_TPREL_G2", "TLSLE_MOVW_TPREL_G1", "TLSLE_MOVW_TPREL_G1_NC",
		"TLSLE_MOVW_TPREL_G0", "TLSLE_MOVW_TPREL_G0_NC", "TLSLE_ADD_TPREL_HI12", "TLSLE_ADD_TPREL_LO12",
		"TLSLE_ADD_TPREL_LO12_NC"}},
	{512, []string{"TLSGD_ADR_PREL21", "TLSGD_ADR_PAGE21", "TLSGD_ADD_LO12_NC", "TLSGD_MOVW_G1",
		"TLSGD_MOVW_G0_NC", "TLSLD_ADR_PREL21", "TLSLD_ADR_PAGE21"}},
	{309, []string{"GOT_LD_PREL19", "LD64_GOTOFF_LO15", "ADR_GOT_PAGE", "LD64_GOT_LO12_NC",
		"LD64_GOTPAGE_LO15"}},
	{299, []string{"LDST128_ABS_LO12_NC"}},
	{282, []string{"JUMP26", "CALL26", "LDST16_ABS_LO12_NC", "LDST32_ABS_LO12_NC",
		"LDST64_ABS_LO12_NC"}},
	{256, []string{"NULL", "ABS64", "ABS32", "ABS16",
		"PREL64", "PREL32", "PREL16", "MOVW_UABS_G0",
		"MOVW_UABS_G0_NC", "MOVW_UABS_G1", "MOVW_UABS_G1_NC", "MOVW_UABS_G2",
		"MOVW_UABS_G2_NC", "MOVW_UABS_G3", "MOVW_SABS_G0", "MOVW_SABS_G1",
		"MOVW_SABS_G2", "LD_PREL_LO19", "ADR_PREL_LO21", "ADR_PREL_PG_HI21",
		"ADR_PREL_PG_HI21_NC", "ADD_ABS_LO12_NC", "LDST8_ABS_LO12_NC", "TSTBR14",
		"CONDBR19"}},
	{180, []string{"P32_COPY", "P32_GLOB_DAT", "P32_JUMP_SLOT", "P32_RELATIVE",
		"P32_TLS_DTPMOD", "P32_TLS_DTPREL", "P32_TLS_TPREL", "P32_TLSDESC",
		"P32_IRELATIVE"}},
	{122, []string{"P32_TLSDESC_LD_PREL19", "P32_TLSDESC_ADR_PREL21", "P32_TLSDESC_ADR_PAGE21", "P32_TLSDESC_LD32_LO12_NC",
		"P32_TLSDESC_ADD_LO12_NC", "P32_TLSDESC_CALL"}},
	{103, []string{"P32_TLSIE_ADR_GOTTPREL_PAGE21", "P32_TLSIE_LD32_GOTTPREL_LO12_NC", "P32_TLSIE_LD_GOTTPREL_PREL19", "P32_TLSLE_MOVW_TPREL_G1",
		"P32_TLSLE_MOVW_TPREL_G0", "P32_TLSLE_MOVW_TPREL_G0_NC", "P32_TLSLE_ADD_TPREL_HI12", "P32_TLSLE_ADD_TPREL_LO12",
		"P32_TLSLE_ADD_TPREL_LO12_NC"}},
	{81, []string{"P32_TLSGD_ADR_PAGE21", "P32_TLSGD_ADD_LO12_NC"}},
	{25, []string{"P32_GOT_LD_PREL19", "P32_ADR_GOT_PAGE", "P32_LD32_GOT_LO12_NC"}},
	{0, []string{"NONE", "P32_ABS32", "P32_ABS16", "P32_PREL32",
		"P32_PREL16", "P32_MOVW_UABS_G0", "P32_MOVW_UABS_G0_NC", "P32_MOVW_UABS_G1",
		"P32_MOVW_SABS_G0", "P32_LD_PREL_LO19", "P32_ADR_PREL_LO21", "P32_ADR_PREL_PG_HI21",
		"P32_ADD_ABS_LO12_NC", "P32_LDST8_ABS_LO12_NC", "P32_LDST16_ABS_LO12_NC", "P32_LDST32_ABS_LO12_NC",
		"P32_LDST64_ABS_LO12_NC", "P32_LDST128_ABS_LO12_NC", "P32_TSTBR14", "P32_CONDBR19",
		"P32_JUMP26", "P32_CALL26"}},
}

func expected(index int) string {
	n := uint32(index)
	for _, block := range suffixBlocks {
		if n < block.base {
			continue
		}
		i := n - block.base
		if i < uint32(len(block.suffixes)) {
			return "R_AARCH64_" + block.suffixes[i]
		}
		last := uint32(len(block.suffixes) - 1)
		return "R_AARCH64_" + block.suffixes[last] + "+" + strconv.FormatUint(uint64(i-last), 10)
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
		for _, x := range []int64{-(1 << 32), 1 << 32, (1 << 32) + 1032} {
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
		relocation := elf.R_AARCH64(index)
		plain := expected(index)
		if got := relocation.String(); got != plain {
			log.Fatalf("Go R_AARCH64(%d).String() = %q, want %q", index, got, plain)
		}
		qualified := "elf." + plain
		if got := relocation.GoString(); got != qualified {
			log.Fatalf("Go R_AARCH64(%d).GoString() = %q, want %q", index, got, qualified)
		}
		want[i] = plain + "|" + qualified
	}
	for i, got := range check.LeanRows("godiff-debug-elf-aarch64-relocations", len(indexes), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("Lean R_AARCH64(%d) = %q, want %q", indexes[i], got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean AArch64 relocation enum cases per method agreed with the range specification\n", len(indexes))
}
