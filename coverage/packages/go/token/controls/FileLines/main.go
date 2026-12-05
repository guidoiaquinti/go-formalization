package main

import (
	"fmt"
	"go/token"
	"log"
	"math"
	"slices"
)

func expect(ok bool, message string) {
	if !ok {
		log.Fatal(message)
	}
}

func panics(f func()) (got bool) {
	defer func() { got = recover() != nil }()
	f()
	return false
}

func main() {
	f := token.NewFileSet().AddFile("original", 11, 12)
	expect(f.End() == 23, "End omitted the base")
	expect(f.Pos(-1) == 11 && f.Pos(4) == 15 && f.Pos(13) == 23, "Pos did not clamp before adding the base")
	expect(f.Offset(10) == 0 && f.Offset(15) == 4 && f.Offset(24) == 12, "Offset did not subtract the base and clamp")
	expect(f.Offset(token.Pos(math.MinInt)) == 12, "Offset did not wrap the signed difference before clamping")
	expect(panics(func() { _ = (*token.File)(nil).End() }), "nil End returned")

	table := make([]int, 2, 8)
	table[1] = 4
	expect(f.SetLines(table), "SetLines rejected sorted table")
	expect(f.LineCount() == 2 && f.Lines()[1] == 4 && cap(f.Lines()) == 8 && &f.Lines()[0] == &table[0], "line count or original backing was lost")
	expect(!f.SetLines([]int{0, 0}) && !f.SetLines([]int{0, 12}) && &f.Lines()[0] == &table[0], "SetLines replaced accepted table with an invalid one")
	f.AddLine(8)
	f.AddLine(7)
	f.AddLine(8)
	f.AddLine(12)
	expect(slices.Equal(f.Lines(), []int{0, 4, 8}), "AddLine did not preserve the strictly increasing in-file offsets")

	f.AddLineColumnInfo(1, "adjusted", 50, 0)
	f.AddLineColumnInfo(1, "duplicate", 99, 99)
	f.AddLineInfo(12, "outside", 200)
	expect(f.PositionFor(f.Pos(6), true) == (token.Position{Filename: "adjusted", Offset: 6, Line: 51, Column: 0}), "PositionFor lost the unknown column across a physical line")
	expect(f.PositionFor(f.Pos(6), false) == (token.Position{Filename: "original", Offset: 6, Line: 2, Column: 3}), "unadjusted position consulted alternative information")
	f.AddLineInfo(8, "legacy", 80)
	expect(f.Position(f.Pos(8)) == (token.Position{Filename: "legacy", Offset: 8, Line: 80, Column: 1}), "legacy directive did not select column one")
	expect(f.Line(f.Pos(9)) == 80 && f.Line(token.NoPos) == 0, "Line failed adjusted resolution or NoPos")
	expect(f.LineStart(3) == 19 && panics(func() { f.LineStart(0) }) && panics(func() { f.LineStart(4) }), "LineStart used adjusted line numbers or missed bounds")

	expect(panics(func() { f.MergeLine(3) }) && slices.Equal(f.Lines(), []int{0, 4, 8}), "invalid MergeLine changed the table")
	f.MergeLine(1)
	expect(slices.Equal(f.Lines(), []int{0, 8}) && &f.Lines()[0] == &table[0], "MergeLine did not remove the next offset in place")
	content := []byte{0xff, '\r', '\n', '\n', 0x80, '\n'}
	formatted := token.NewFileSet().AddFile("raw", 1, len(content))
	formatted.SetLinesForContent(content)
	expect(slices.Equal(formatted.Lines(), []int{0, 3, 4}), "content scan treated CR or final LF as a line start")
	formatted.SetLinesForContent(nil)
	expect(formatted.Lines() == nil && formatted.LineCount() == 0, "empty content did not install a nil table")
	expect(formatted.SetLines([]int{}) && formatted.Lines() != nil, "SetLines lost empty-table nilness")
	fmt.Println("File line, bounds, and directive controls passed")
}
