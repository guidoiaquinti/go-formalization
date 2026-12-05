package main

import (
	"fmt"
	"log"
	"math"
	"unicode"
)

type outcome struct {
	member   bool
	panicked bool
}

func observe(call func() bool) (got outcome) {
	defer func() {
		if recover() != nil {
			got.panicked = true
		}
	}()
	return outcome{member: call()}
}

func main() {
	for _, size := range []int{18, 19} {
		table := &unicode.RangeTable{LatinOffset: 1}
		table.R16 = append(table.R16, unicode.Range16{Lo: 'A', Hi: 'C', Stride: 2})
		for i := 1; i < size; i++ {
			lo := uint16(0xff00 + 8*i)
			table.R16 = append(table.R16, unicode.Range16{Lo: lo, Hi: lo + 6, Stride: 4})
		}
		for i := range size {
			lo := uint32(0x10000 + 8*i)
			table.R32 = append(table.R32, unicode.Range32{Lo: lo, Hi: lo + 6, Stride: 4})
		}
		for _, test := range []struct {
			r    rune
			want bool
		}{
			{'A', true}, {'B', false}, {'C', true},
			{0xff07, false}, {0xff08, true}, {0xff0c, true}, {0xff0e, false},
			{0xff8c, true}, {0xff90, size == 19}, {0xff94, size == 19}, {0xffff, false},
			{0x10000, true}, {0x10004, true}, {0x10006, false}, {0x10007, false},
			{0x1008c, true}, {0x10090, size == 19}, {0x10094, size == 19},
			{math.MinInt32, false}, {-1, false}, {math.MaxInt32, false},
		} {
			if got := unicode.Is(table, test.r); got != test.want {
				log.Fatalf("Is with %d ranges at %#x = %t, want %t", size, test.r, got, test.want)
			}
		}
	}
	for _, r := range []rune{-1, 'A', 0x10000} {
		if got := observe(func() bool { return unicode.Is(nil, r) }); got != (outcome{panicked: true}) {
			log.Fatalf("Is(nil, %#x) = %+v, want panic", r, got)
		}
	}

	hit := &unicode.RangeTable{R16: []unicode.Range16{{Lo: 'A', Hi: 'C', Stride: 2}}}
	miss := &unicode.RangeTable{R16: []unicode.Range16{{Lo: 'B', Hi: 'B', Stride: 1}}}
	cases := []struct {
		name   string
		r      rune
		tables []*unicode.RangeTable
		want   outcome
	}{
		{"nil list", 'A', nil, outcome{}},
		{"empty list", 'A', []*unicode.RangeTable{}, outcome{}},
		{"only misses", 'A', []*unicode.RangeTable{miss, {}}, outcome{}},
		{"match before nil", 'A', []*unicode.RangeTable{miss, hit, nil}, outcome{member: true}},
		{"nil before match", 'A', []*unicode.RangeTable{miss, nil, hit}, outcome{panicked: true}},
		{"stride hole reaches nil", 'B', []*unicode.RangeTable{hit, nil, miss}, outcome{panicked: true}},
		{"negative reaches nil", -1, []*unicode.RangeTable{hit, nil}, outcome{panicked: true}},
	}
	for _, test := range cases {
		gotIn := observe(func() bool { return unicode.In(test.r, test.tables...) })
		gotOne := observe(func() bool { return unicode.IsOneOf(test.tables, test.r) })
		if gotIn != test.want || gotOne != test.want {
			log.Fatalf("%s: In=%+v IsOneOf=%+v, want %+v", test.name, gotIn, gotOne, test.want)
		}
	}
	fmt.Printf("Is passed 45 native cases; In and IsOneOf each passed %d ordered table cases\n", len(cases))
}
