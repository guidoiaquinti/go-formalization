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

func expected(index int) string {
	n := uint32(index)
	var base uint32
	var name string
	switch {
	case n >= 65535:
		base, name = 65535, "SHN_XINDEX"
	case n >= 65522:
		base, name = 65522, "SHN_COMMON"
	case n >= 65521:
		base, name = 65521, "SHN_ABS"
	case n >= 65312:
		base, name = 65312, "SHN_LOOS"
	case n >= 65280:
		base, name = 65280, "SHN_LOPROC"
	default:
		name = "SHN_UNDEF"
	}
	if n == base {
		return name
	}
	return name + "+" + strconv.FormatUint(uint64(n-base), 10)
}

func main() {
	indexes := make([]int, 0, 115545)
	for index := range 1 << 16 {
		indexes = append(indexes, index)
	}
	indexes = append(indexes, math.MinInt, math.MaxInt, -65536, -257, -1, 65536)
	if strconv.IntSize == 64 {
		for _, x := range []int64{-(1 << 32), 1 << 32, (1 << 32) + 65280} {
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
		fmt.Fprintln(&input, index)
		plain := expected(index)
		if got := elf.SectionIndex(index).String(); got != plain {
			log.Fatalf("SectionIndex(%d).String() = %q, want %q", index, got, plain)
		}
		qualified := "elf." + plain
		if got := elf.SectionIndex(index).GoString(); got != qualified {
			log.Fatalf("SectionIndex(%d).GoString() = %q, want %q", index, got, qualified)
		}
		want[i] = plain + "|" + qualified
	}
	for i, got := range check.LeanRows("godiff-debug-elf-section-index", len(indexes), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("Lean SectionIndex(%d) = %q, want %q", indexes[i], got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean section index cases per method agreed with the range specification\n", len(indexes))
}
