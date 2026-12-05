package main

import (
	"debug/dwarf"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	name                                 string
	size, bitSize, bitOffset, dataOffset int64
	count                                int64
	nilReference                         bool
}

type element struct {
	dwarf.BasicType
	sizeCalls   int
	stringCalls int
}

func (e *element) Size() int64 {
	e.sizeCalls++
	return e.BasicType.Size()
}

func (e *element) String() string {
	e.stringCalls++
	return e.BasicType.String()
}

func render(s string) string {
	parts := make([]string, len(s))
	for i, b := range []byte(s) {
		parts[i] = strconv.Itoa(int(b))
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func run() error {
	names := []string{"", "int", "char", "size_t", "a b", "λ", "\x00\xff"}
	bounds := []int64{math.MinInt64, -2, -1, 0, 1, 2, 8, 64, math.MaxInt64}
	var fixtures []fixture
	for _, name := range names {
		for _, size := range bounds {
			for _, count := range bounds {
				fixtures = append(fixtures, fixture{name, size, 1, 2, 3, count, count%2 == 0})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			count := int64(random.Uint64())
			if random.IntN(2) == 0 {
				count = bounds[random.IntN(len(bounds))]
			}
			fixtures = append(fixtures, fixture{
				name: names[random.IntN(len(names))], size: int64(random.Uint64()),
				bitSize: int64(random.Uint64()), bitOffset: int64(random.Uint64()), dataOffset: int64(random.Uint64()),
				count: count, nilReference: random.IntN(2) == 0,
			})
		}
	}
	var input strings.Builder
	for _, f := range fixtures {
		ref := 1
		if f.nilReference {
			ref = 0
		}
		fmt.Fprintf(&input, "%d %d %d %d %d %d", f.size, f.bitSize, f.bitOffset, f.dataOffset, f.count, ref)
		for _, b := range []byte(f.name) {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
	}
	for i, got := range check.LeanRows("godiff-dwarf-type-basics", len(fixtures), strings.NewReader(input.String())) {
		f := fixtures[i]
		common := dwarf.CommonType{Name: f.name, ByteSize: f.size}
		basic := dwarf.BasicType{CommonType: common, BitSize: f.bitSize, BitOffset: f.bitOffset, DataBitOffset: f.dataOffset}
		e := &element{BasicType: basic}
		array := &dwarf.ArrayType{CommonType: dwarf.CommonType{ByteSize: 123}, Type: e, StrideBitSize: 777, Count: f.count}
		c, b := &common, &basic
		ref := 1
		if f.nilReference {
			c, b, ref = nil, nil, 0
		}
		if c.Common() != c || b.Basic() != b {
			return fmt.Errorf("case %d: accessor returned a different pointer", i)
		}
		commonSize, basicName, arrayName, arraySize := common.Size(), basic.String(), array.String(), array.Size()
		wantSizeCalls := 1
		if f.count == -1 {
			wantSizeCalls = 0
		}
		if e.stringCalls != 1 || e.sizeCalls != wantSizeCalls {
			return fmt.Errorf("case %d: element was called %d times for String and %d times for Size", i, e.stringCalls, e.sizeCalls)
		}
		want := fmt.Sprintf("%d %d %d %s %s %d", ref, commonSize, ref, render(basicName), render(arrayName), arraySize)
		if got != want {
			return fmt.Errorf("case %d (%+v): Lean %q, Go %q", i, f, got, want)
		}
	}
	if size := (&dwarf.ArrayType{Count: -1}).Size(); size != 0 {
		return fmt.Errorf("incomplete array with no element has size %d", size)
	}
	fmt.Printf("%d deterministic DWARF type fixtures matched across six declarations\n", len(fixtures))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
