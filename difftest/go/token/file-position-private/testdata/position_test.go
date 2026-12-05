package token

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanFilePositionPrivate(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FILE_POSITION_PRIVATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := bufio.NewReader(file)
	for row := 0; ; row++ {
		var base, size, offset, pos, adjusted, withLines, altColumn int
		var fix, name, off, line, col, unpackedName, unpackedLine, unpackedColumn, index int
		n, err := fmt.Fscan(input, &base, &size, &offset, &pos, &adjusted, &withLines, &altColumn, &fix, &name, &off, &line, &col, &unpackedName, &unpackedLine, &unpackedColumn, &index)
		if n == 0 && err == io.EOF && row > 0 {
			return
		}
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		target := File{name: "base.go", base: base, size: size}
		if withLines == 1 {
			target.lines = []int{0, 2}
		}
		if size > 1 {
			target.infos = []lineInfo{{1, "alt.go", 20, altColumn}}
		}
		if got := target.fixOffset(offset); got != fix {
			t.Fatalf("row %d: fixOffset(%d) = %d, want %d", row, offset, got, fix)
		}
		p := target.position(Pos(pos), adjusted == 1)
		names := []string{"", "base.go", "alt.go"}
		want := Position{Filename: names[name], Offset: off, Line: line, Column: col}
		if p != want {
			t.Fatalf("row %d: position(%d, %t) = %+v, want %+v", row, pos, adjusted == 1, p, want)
		}
		directOffset := fix
		if offset < 0 {
			directOffset = -1
		}
		filename, gotLine, gotColumn := target.unpack(directOffset, adjusted == 1)
		if filename != names[unpackedName] || gotLine != unpackedLine || gotColumn != unpackedColumn {
			t.Fatalf("row %d: unpack(%d, %t) = %q:%d:%d, want %q:%d:%d", row, directOffset, adjusted == 1,
				filename, gotLine, gotColumn, names[unpackedName], unpackedLine, unpackedColumn)
		}
		var searchTable []lineInfo
		if size > 0 {
			searchTable = []lineInfo{{Offset: -2}, {Offset: 1}, {Offset: 1}, {Offset: 4}}
		}
		if got := searchLineInfos(searchTable, offset); got != index {
			t.Fatalf("row %d: searchLineInfos(%v, %d) = %d, want %d", row, searchTable, offset, got, index)
		}
	}
}
