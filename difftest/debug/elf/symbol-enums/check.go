package main

import (
	"debug/elf"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type enumName struct {
	value uint32
	name  string
}

func spec(names []enumName, input int) []string {
	value := uint32(input)
	next, exact := slices.BinarySearchFunc(names, value, func(entry enumName, key uint32) int {
		if entry.value < key {
			return -1
		}
		if entry.value > key {
			return 1
		}
		return 0
	})
	if exact {
		return []string{names[next].name, "elf." + names[next].name}
	}
	if next == 0 {
		numeric := strconv.FormatUint(uint64(value), 10)
		return []string{numeric, numeric}
	}
	base := names[next-1]
	text := base.name + "+" + strconv.FormatUint(uint64(value-base.value), 10)
	return []string{text, "elf." + text}
}

func main() {
	var input strings.Builder
	var wants []string
	var enums, extract, insert int
	appendCase := func(row, got, want string) {
		if got != want {
			log.Fatalf("profile %s: Go returned %q, want %q", row, got, want)
		}
		fmt.Fprintln(&input, row)
		wants = append(wants, want)
	}
	appendEnum := func(value int) {
		b, t, v, c := elf.SymBind(value), elf.SymType(value), elf.SymVis(value), elf.CompressionType(value)
		got := []string{b.String(), b.GoString(), t.String(), t.GoString(),
			v.String(), v.GoString(), c.String(), c.GoString()}
		want := slices.Concat(spec(symBindNames, value), spec(symTypeNames, value), spec(symVisNames, value), spec(compressionTypeNames, value))
		appendCase(fmt.Sprintf("0 %d", value), strings.Join(got, "|"), strings.Join(want, "|"))
		enums++
	}
	appendInfo := func(bind, typ int) {
		// Convert the signed inputs by Euclidean remainder before packing.
		nibble := func(n int) int { return (n%16 + 16) % 16 }
		want := 16*nibble(bind) + nibble(typ)
		got := int(elf.ST_INFO(elf.SymBind(bind), elf.SymType(typ)))
		appendCase(fmt.Sprintf("2 %d %d", bind, typ), strconv.Itoa(got), strconv.Itoa(want))
		insert++
	}
	for i := range 1024 {
		appendEnum(i)
	}
	for _, table := range [][]enumName{symBindNames, symTypeNames, symVisNames, compressionTypeNames} {
		for _, entry := range table {
			for _, offset := range []uint32{^uint32(0), 0, 1} {
				appendEnum(int(entry.value + offset))
			}
		}
	}
	for _, i := range []int{math.MinInt, math.MinInt + 1, -1, 0, 1, math.MaxInt - 1, math.MaxInt} {
		appendEnum(i)
	}
	if strconv.IntSize == 64 {
		high, low := (int64(1)<<32)-1, (-int64(1)<<32)+4
		appendEnum(int(high))
		appendEnum(int(low))
	}
	for i := range 256 {
		b := byte(i)
		got := fmt.Sprintf("%d|%d|%d", elf.ST_BIND(b), elf.ST_TYPE(b), elf.ST_VISIBILITY(b))
		want := fmt.Sprintf("%d|%d|%d", i/16, i%16, i%4)
		appendCase(fmt.Sprintf("1 %d", i), got, want)
		extract++
		appendInfo(i/16, i%16)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 21600 {
			appendEnum(int(rng.Uint64()))
			appendInfo(int(rng.Uint64()), int(rng.Uint64()))
		}
	}
	for i, got := range check.LeanRows("godiff-debug-elf-symbol-enums", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean returned %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d enum, %d extraction and %d packing profiles agreed in Go and Lean\n", enums, extract, insert)
}

var symBindNames = []enumName{
	{0, "STB_LOCAL"},
	{1, "STB_GLOBAL"},
	{2, "STB_WEAK"},
	{10, "STB_LOOS"},
	{12, "STB_HIOS"},
	{13, "STB_LOPROC"},
	{15, "STB_HIPROC"},
}

var symTypeNames = []enumName{
	{0, "STT_NOTYPE"},
	{1, "STT_OBJECT"},
	{2, "STT_FUNC"},
	{3, "STT_SECTION"},
	{4, "STT_FILE"},
	{5, "STT_COMMON"},
	{6, "STT_TLS"},
	{8, "STT_RELC"},
	{9, "STT_SRELC"},
	{10, "STT_LOOS"},
	{12, "STT_HIOS"},
	{13, "STT_LOPROC"},
	{15, "STT_HIPROC"},
}

var symVisNames = []enumName{
	{0x0, "STV_DEFAULT"},
	{0x1, "STV_INTERNAL"},
	{0x2, "STV_HIDDEN"},
	{0x3, "STV_PROTECTED"},
}

var compressionTypeNames = []enumName{
	{1, "COMPRESS_ZLIB"},
	{2, "COMPRESS_ZSTD"},
	{0x60000000, "COMPRESS_LOOS"},
	{0x6fffffff, "COMPRESS_HIOS"},
	{0x70000000, "COMPRESS_LOPROC"},
	{0x7fffffff, "COMPRESS_HIPROC"},
}
