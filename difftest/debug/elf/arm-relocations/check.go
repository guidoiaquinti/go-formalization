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

func checkGap(index int, text string) {
	n := uint32(index)
	var base uint32
	var name string
	switch {
	case n >= 256:
		base, name = 255, "R_ARM_RBASE"
	case n > 160 && n < 249:
		base, name = 160, "R_ARM_IRELATIVE"
	case n > 135 && n < 160:
		base, name = 135, "R_ARM_THM_ALU_ABS_G3"
	default:
		return
	}
	want := name + "+" + strconv.FormatUint(uint64(n-base), 10)
	if text != want {
		log.Fatalf("R_ARM(%d).String() = %q, want %q", index, text, want)
	}
}

func main() {
	indexes := make([]int, 0, 116545)
	for index := range 1 << 16 {
		indexes = append(indexes, index)
	}
	indexes = append(indexes, math.MinInt, math.MaxInt, -65536, -257, -1, 65536)
	if strconv.IntSize == 64 {
		for _, x := range []int64{-(1 << 32), 1 << 32, (1 << 32) + 135} {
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
		relocation := elf.R_ARM(index)
		plain := relocation.String()
		checkGap(index, plain)
		qualified := "elf." + plain
		if got := relocation.GoString(); got != qualified {
			log.Fatalf("Go R_ARM(%d).GoString() = %q, want %q", index, got, qualified)
		}
		want[i] = plain + "|" + qualified
	}
	for i, got := range check.LeanRows("godiff-debug-elf-arm-relocations", len(indexes), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("Lean R_ARM(%d) = %q, want %q", indexes[i], got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean ARM relocation enum cases per method agreed\n", len(indexes))
}
