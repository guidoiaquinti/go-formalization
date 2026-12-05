package main

import (
	"fmt"
	"go/token"
	"log"
	"math"
	"math/rand/v2"
	"sort"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var names = []string{"", "original.go", "alt.go", "δ\xff.go"}

type directive struct{ off, name, line, column int }

func expected(base, size, pos int, starts []int, infos []directive, adjusted bool) token.Position {
	if pos == 0 {
		return token.Position{}
	}
	off := 0
	switch {
	case pos < math.MinInt+base, pos >= base+size:
		off = size
	case pos > base:
		off = pos - base
	}
	view := token.Position{Filename: names[1], Offset: off}
	line := sort.Search(len(starts), func(i int) bool { return starts[i] > off })
	if line != 0 {
		view.Line, view.Column = line, 1+off-starts[line-1]
	}
	if adjusted {
		i := sort.Search(len(infos), func(i int) bool { return infos[i].off > off })
		if i != 0 {
			d := infos[i-1]
			view.Filename = names[d.name]
			origin := sort.Search(len(starts), func(i int) bool { return starts[i] > d.off })
			if origin != 0 {
				view.Line = d.line + line - origin
				if d.column == 0 {
					view.Column = 0
				} else if origin == line {
					view.Column = d.column + off - d.off
				}
			}
		}
	}
	return view
}

func render(p token.Position) string {
	for name, value := range names {
		if p.Filename == value {
			return fmt.Sprintf("%d,%d,%d,%d", name, p.Offset, p.Line, p.Column)
		}
	}
	log.Fatalf("unexpected filename %q", p.Filename)
	return ""
}

func main() {
	var nilFile *token.File
	if nilFile.Position(token.NoPos) != (token.Position{}) ||
		nilFile.PositionFor(token.NoPos, false) != (token.Position{}) || nilFile.Line(token.NoPos) != 0 {
		log.Fatal("NoPos did not bypass the file receiver")
	}
	var input strings.Builder
	var rows, wants []string
	appendCase := func(base, size, pos int, starts []int, infos []directive) {
		file := token.NewFileSet().AddFile(names[1], base, size)
		if !file.SetLines(starts) {
			log.Fatalf("fixture line table rejected: %v", starts)
		}
		for _, d := range infos {
			file.AddLineColumnInfo(d.off, names[d.name], d.line, d.column)
		}
		unadjusted, adjusted := expected(base, size, pos, starts, infos, false), expected(base, size, pos, starts, infos, true)
		if p, q, d := file.PositionFor(token.Pos(pos), false), file.PositionFor(token.Pos(pos), true), file.Position(token.Pos(pos)); p != unadjusted || q != adjusted || d != adjusted {
			log.Fatalf("base=%d size=%d pos=%d lines=%v infos=%v: got (%+v,%+v,%+v), want (%+v,%+v,%+v)",
				base, size, pos, starts, infos, p, q, d, unadjusted, adjusted, adjusted)
		}
		if got := file.Line(token.Pos(pos)); got != adjusted.Line {
			log.Fatalf("base=%d size=%d pos=%d: Line returned %d, want %d", base, size, pos, got, adjusted.Line)
		}
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d %d %d", strconv.IntSize, base, size, pos, len(starts))
		for _, start := range starts {
			fmt.Fprintf(&row, " %d", start)
		}
		for _, d := range infos {
			fmt.Fprintf(&row, " %d %d %d %d", d.off, d.name, d.line, d.column)
		}
		wire := row.String()
		fmt.Fprintln(&input, wire)
		rows = append(rows, wire)
		wants = append(wants, render(unadjusted)+" "+render(adjusted)+" "+render(adjusted)+" "+strconv.Itoa(adjusted.Line))
	}

	for _, lines := range [][]int{nil, {0}, {0, 4, 9}, {3, 10}} {
		for _, infos := range [][]directive{nil, {{0, 2, 10, 0}}, {{0, 3, 10, 2}, {7, 0, 72, -3}}} {
			for _, pos := range []int{math.MinInt, -1, 0, 1, 2, 3, 5, 6, 8, 9, 12, 14, 15, math.MaxInt} {
				appendCase(2, 12, pos, lines, infos)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := 1 + random.IntN(24)
			base := 1 + random.IntN(1000)
			var lines []int
			var infos []directive
			for i := range size {
				if random.IntN(5) == 0 {
					lines = append(lines, i)
				}
				if random.IntN(6) == 0 {
					infos = append(infos, directive{i, random.IntN(len(names)), random.IntN(200) - 5, random.IntN(20) - 3})
				}
			}
			appendCase(base, size, base+random.IntN(size+5)-2, lines, infos)
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-file-position", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d File.Line, File.Position and File.PositionFor profiles agreed in Go and Lean\n", len(rows))
}
