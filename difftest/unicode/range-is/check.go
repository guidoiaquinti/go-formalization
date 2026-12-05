package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func observe(f func() bool) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	return strconv.FormatBool(f())
}

func addRange(input *bytes.Buffer, r rune, lo, hi, stride uint32) bool {
	fmt.Fprintf(input, " %d %d %d", lo, hi, stride)
	// Enumerate members independently of the model's modulo test.
	for member := lo; member <= hi; member += stride {
		if int64(r) == int64(member) {
			return true
		}
	}
	return false
}

func encodeTable(input *bytes.Buffer, table *unicode.RangeTable, r rune, includeSize bool) string {
	if table == nil {
		fmt.Fprint(input, " -1")
		if includeSize {
			fmt.Fprint(input, " 0")
		}
		return "panic"
	}
	fmt.Fprintf(input, " %d", len(table.R16))
	if includeSize {
		fmt.Fprintf(input, " %d", 3*(len(table.R16)+len(table.R32)))
	}
	matched := false
	for _, span := range table.R16 {
		matched = addRange(input, r, uint32(span.Lo), uint32(span.Hi), uint32(span.Stride)) || matched
	}
	for _, span := range table.R32 {
		matched = addRange(input, r, span.Lo, span.Hi, span.Stride) || matched
	}
	return strconv.FormatBool(matched)
}

func run() error {
	var input bytes.Buffer
	var expected []string
	add := func(table *unicode.RangeTable, r rune) {
		fmt.Fprintf(&input, "0 %d", r)
		want := encodeTable(&input, table, r, false)
		input.WriteByte('\n')
		if got := observe(func() bool { return unicode.Is(table, r) }); got != want {
			log.Fatalf("unicode.Is(%+v, %U) = %s, want %s", table, r, got, want)
		}
		expected = append(expected, want)
	}
	listCount := 0
	addList := func(tables []*unicode.RangeTable, r rune) {
		fmt.Fprintf(&input, "1 %d %d", r, len(tables))
		want := "false"
		for _, table := range tables {
			decision := encodeTable(&input, table, r, true)
			if want == "false" {
				want = decision
			}
		}
		input.WriteByte('\n')
		gotIn := observe(func() bool { return unicode.In(r, tables...) })
		gotOne := observe(func() bool { return unicode.IsOneOf(tables, r) })
		if gotIn != want || gotOne != want {
			log.Fatalf("table list %d on %U: In=%s IsOneOf=%s, want %s", listCount, r, gotIn, gotOne, want)
		}
		expected = append(expected, want+" "+want)
		listCount++
	}
	listChoices := []*unicode.RangeTable{nil, {}, {R16: []unicode.Range16{{Lo: 'A', Hi: 'C', Stride: 2}}}}
	for _, r := range []rune{-1, 'A', 'B', 'C', 0x10000} {
		addList(nil, r)
		for _, first := range listChoices {
			addList([]*unicode.RangeTable{first}, r)
			for _, second := range listChoices {
				addList([]*unicode.RangeTable{first, second}, r)
				for _, third := range listChoices {
					addList([]*unicode.RangeTable{first, second, third}, r)
				}
			}
		}
	}
	for _, table := range []*unicode.RangeTable{nil, {}, unicode.L, unicode.Nd, unicode.S,
		{R16: []unicode.Range16{{Lo: 65530, Hi: 65535, Stride: 5}},
			R32: []unicode.Range32{{Lo: 65536, Hi: 65544, Stride: 4}}}} {
		for _, r := range []rune{math.MinInt32, -1, 0, 'A', 255, 256, 65529, 65530, 65531,
			65534, 65535, 65536, 65537, 65540, 65544, 65545, unicode.MaxRune,
			unicode.MaxRune + 1, math.MaxInt32} {
			add(table, r)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for sample := range 20_000 {
			table := new(unicode.RangeTable)
			lo := uint32(random.IntN(200))
			count16, count32 := random.IntN(26), random.IntN(26)
			for i := range count16 + count32 {
				if i == count16 {
					lo = 65536 + uint32(random.IntN(200))
				}
				stride := uint32(1 + random.IntN(8))
				hi := lo + stride*uint32(random.IntN(12))
				if i < count16 {
					table.R16 = append(table.R16, unicode.Range16{Lo: uint16(lo), Hi: uint16(hi), Stride: uint16(stride)})
				} else {
					table.R32 = append(table.R32, unicode.Range32{Lo: lo, Hi: hi, Stride: stride})
				}
				lo = hi + uint32(1+random.IntN(8))
			}
			r := rune(random.Uint32())
			switch {
			case sample%4 == 0 && count16 > 0:
				span := table.R16[random.IntN(count16)]
				r = rune(span.Lo) + rune(random.IntN(int(span.Hi-span.Lo)+1))
			case sample%4 == 1 && count32 > 0:
				span := table.R32[random.IntN(count32)]
				r = rune(span.Lo) + rune(random.IntN(int(span.Hi-span.Lo)+1))
			case sample%4 == 2:
				r = rune(random.IntN(8192))
			}
			add(table, r)
			withHit := &unicode.RangeTable{R16: []unicode.Range16{{Lo: 'A', Hi: 'A', Stride: 1}}}
			switch sample % 4 {
			case 0:
				addList([]*unicode.RangeTable{table, nil, withHit}, r)
			case 1:
				addList([]*unicode.RangeTable{nil, table}, r)
			case 2:
				addList([]*unicode.RangeTable{withHit, nil, table}, 'A')
			case 3:
				addList([]*unicode.RangeTable{table, withHit}, r)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-unicode-range-is", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean = %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("unicode.Is: %d cases agreed; In and IsOneOf: %d cases each agreed\n", len(expected)-listCount, listCount)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
