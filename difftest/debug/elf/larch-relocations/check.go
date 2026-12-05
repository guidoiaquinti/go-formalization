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
	"IRELATIVE", "TLS_DESC32", "TLS_DESC64",
}

var operatorsSuffixes = [...]string{
	"MARK_LA", "MARK_PCREL", "SOP_PUSH_PCREL", "SOP_PUSH_ABSOLUTE", "SOP_PUSH_DUP",
	"SOP_PUSH_GPREL", "SOP_PUSH_TLS_TPREL", "SOP_PUSH_TLS_GOT", "SOP_PUSH_TLS_GD",
	"SOP_PUSH_PLT_PCREL", "SOP_ASSERT", "SOP_NOT", "SOP_SUB", "SOP_SL", "SOP_SR", "SOP_ADD",
	"SOP_AND", "SOP_IF_ELSE", "SOP_POP_32_S_10_5", "SOP_POP_32_U_10_12", "SOP_POP_32_S_10_12",
	"SOP_POP_32_S_10_16", "SOP_POP_32_S_10_16_S2", "SOP_POP_32_S_5_20",
	"SOP_POP_32_S_0_5_10_16_S2", "SOP_POP_32_S_0_10_10_16_S2", "SOP_POP_32_U",
	"ADD8", "ADD16", "ADD24", "ADD32", "ADD64", "SUB8", "SUB16", "SUB24", "SUB32", "SUB64",
	"GNU_VTINHERIT", "GNU_VTENTRY",
}

var extendedSuffixes = [...]string{
	"B16", "B21", "B26", "ABS_HI20", "ABS_LO12", "ABS64_LO20", "ABS64_HI12",
	"PCALA_HI20", "PCALA_LO12", "PCALA64_LO20", "PCALA64_HI12", "GOT_PC_HI20", "GOT_PC_LO12",
	"GOT64_PC_LO20", "GOT64_PC_HI12", "GOT_HI20", "GOT_LO12", "GOT64_LO20", "GOT64_HI12",
	"TLS_LE_HI20", "TLS_LE_LO12", "TLS_LE64_LO20", "TLS_LE64_HI12", "TLS_IE_PC_HI20",
	"TLS_IE_PC_LO12", "TLS_IE64_PC_LO20", "TLS_IE64_PC_HI12", "TLS_IE_HI20", "TLS_IE_LO12",
	"TLS_IE64_LO20", "TLS_IE64_HI12", "TLS_LD_PC_HI20", "TLS_LD_HI20", "TLS_GD_PC_HI20",
	"TLS_GD_HI20", "32_PCREL", "RELAX", "DELETE", "ALIGN", "PCREL20_S2", "CFA", "ADD6",
	"SUB6", "ADD_ULEB128", "SUB_ULEB128", "64_PCREL", "CALL36", "TLS_DESC_PC_HI20",
	"TLS_DESC_PC_LO12", "TLS_DESC64_PC_LO20", "TLS_DESC64_PC_HI12", "TLS_DESC_HI20",
	"TLS_DESC_LO12", "TLS_DESC64_LO20", "TLS_DESC64_HI12", "TLS_DESC_LD", "TLS_DESC_CALL",
	"TLS_LE_HI20_R", "TLS_LE_ADD_R", "TLS_LE_LO12_R", "TLS_LD_PCREL20_S2", "TLS_GD_PCREL20_S2",
	"TLS_DESC_PCREL20_S2",
}

func expected(index int) string {
	n := uint32(index)
	switch {
	case n >= 127:
		return "R_LARCH_TLS_DESC_PCREL20_S2+" + strconv.FormatUint(uint64(n-126), 10)
	case n >= 64:
		return "R_LARCH_" + extendedSuffixes[n-64]
	case n >= 59:
		return "R_LARCH_GNU_VTENTRY+" + strconv.FormatUint(uint64(n-58), 10)
	case n >= 20:
		return "R_LARCH_" + operatorsSuffixes[n-20]
	case n >= 15:
		return "R_LARCH_TLS_DESC64+" + strconv.FormatUint(uint64(n-14), 10)
	default:
		return "R_LARCH_" + coreSuffixes[n]
	}
}

func main() {
	indexes := make([]int, 0, 116545)
	for index := range 1 << 16 {
		indexes = append(indexes, index)
	}
	indexes = append(indexes, math.MinInt, math.MaxInt, -65536, -257, -1, 65536)
	if strconv.IntSize == 64 {
		for _, x := range []int64{-(1 << 32), 1 << 32, (1 << 32) + 126} {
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
		relocation := elf.R_LARCH(index)
		plain := expected(index)
		if got := relocation.String(); got != plain {
			log.Fatalf("Go R_LARCH(%d).String() = %q, want %q", index, got, plain)
		}
		qualified := "elf." + plain
		if got := relocation.GoString(); got != qualified {
			log.Fatalf("Go R_LARCH(%d).GoString() = %q, want %q", index, got, qualified)
		}
		want[i] = plain + "|" + qualified
	}
	for i, got := range check.LeanRows("godiff-debug-elf-larch-relocations", len(indexes), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("Lean R_LARCH(%d) = %q, want %q", indexes[i], got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean LoongArch relocation enum cases per method agreed with the range specification\n", len(indexes))
}
