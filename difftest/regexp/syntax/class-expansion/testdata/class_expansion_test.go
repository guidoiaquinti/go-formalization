package syntax

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unsafe"
)

type classExpansionFixture struct {
	Backing, Class []rune
	Table          []uint32
	Size           int
	Point          rune
	Fold           bool
	Want           string
}

func showExpansion(input []rune) string {
	text := make([]string, 0, len(input))
	for _, r := range input {
		text = append(text, strconv.Itoa(int(r)))
	}
	return strings.Join(text, ",")
}

func expansionTable(data []uint32) *unicode.RangeTable {
	var table unicode.RangeTable
	for i := 0; i < len(data); i += 3 {
		lo, hi, stride := data[i], data[i+1], data[i+2]
		if hi <= 0xffff {
			table.R16 = append(table.R16, unicode.Range16{Lo: uint16(lo), Hi: uint16(hi), Stride: uint16(stride)})
		} else {
			table.R32 = append(table.R32, unicode.Range32{Lo: lo, Hi: hi, Stride: stride})
		}
	}
	for _, row := range table.R16 {
		if row.Hi > unicode.MaxLatin1 {
			break
		}
		table.LatinOffset++
	}
	return &table
}

func contentMatches(input []rune, point rune) bool {
	for i := 0; i < len(input); i += 2 {
		if input[i] <= point && point <= input[i+1] {
			return true
		}
	}
	return false
}

func foldMatches(input []rune, point rune) bool {
	if contentMatches(input, point) {
		return true
	}
	for next := unicode.SimpleFold(point); next != point; next = unicode.SimpleFold(next) {
		if contentMatches(input, next) {
			return true
		}
	}
	return false
}

func compareExpansion(t *testing.T, output []rune, want func(rune) bool, groups ...[]rune) {
	t.Helper()
	for _, input := range append(groups, output) {
		for _, edge := range input {
			for point := max(0, edge-1); point <= min(unicode.MaxRune, edge+1); point++ {
				if contentMatches(output, point) != want(point) {
					t.Fatalf("semantic disagreement at U+%04X for output %v", point, output)
				}
			}
		}
	}
}

func expansionTrace(t *testing.T, c classExpansionFixture) string {
	class := slices.Clone(c.Class)
	clean := cleanClass(&class)
	compareExpansion(t, clean, func(r rune) bool { return contentMatches(c.Class, r) }, c.Class)
	out := []string{showExpansion(clean), showExpansion(class)}
	table := expansionTable(c.Table)
	var tableEdges []rune
	for i := 0; i < len(c.Table); i += 3 {
		tableEdges = append(tableEdges, rune(c.Table[i]), rune(c.Table[i+1]))
	}
	visible := c.Backing[:2*c.Size]
	save := func(fn func([]rune) []rune, oracle func(rune) bool, edges []rune) {
		back := make([]rune, len(c.Backing))
		copy(back, c.Backing)
		got := fn(back[:2*c.Size])
		compareExpansion(t, got, func(r rune) bool { return contentMatches(visible, r) || oracle(r) }, visible, edges)
		shared := unsafe.SliceData(back) == unsafe.SliceData(got)
		out = append(out, fmt.Sprintf("%s/%s/%d", showExpansion(got), showExpansion(back), boolInt(shared)))
	}
	var flags Flags
	if c.Fold {
		flags = FoldCase
	}
	literal := []rune{c.Point, c.Point}
	save(func(dst []rune) []rune { return appendLiteral(dst, c.Point, flags) }, func(r rune) bool {
		if c.Fold {
			return foldMatches(literal, r)
		}
		return r == c.Point
	}, literal)
	first := literal
	if len(c.Class) > 0 {
		first = c.Class[:2]
	}
	save(func(dst []rune) []rune { return appendFoldedRange(dst, first[0], first[1]) },
		func(r rune) bool { return foldMatches(first, r) }, first)
	save(func(dst []rune) []rune { return appendFoldedClass(dst, c.Class) },
		func(r rune) bool { return foldMatches(c.Class, r) }, c.Class)
	save(func(dst []rune) []rune { return appendTable(dst, table) },
		func(r rune) bool { return unicode.Is(table, r) }, tableEdges)
	save(func(dst []rune) []rune { return appendNegatedTable(dst, table) },
		func(r rune) bool { return !unicode.Is(table, r) }, tableEdges)
	return strings.Join(out, "|")
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func TestGoLeanClassExpansion(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_CLASS_EXPANSION"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c classExpansionFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d class expansion observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		if got := expansionTrace(t, c); got != c.Want {
			t.Fatalf("case %d %+v: got %q, want %q", i, c, got, c.Want)
		}
	}
}
