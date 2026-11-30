package syntax

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanPositionDisplay(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_POSITION_DISPLAY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for row := 0; ; row++ {
		var c struct {
			V    [13]uint64
			Want string
		}
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned position display rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		v := c.V
		f := NewTrimmedFileBase("main.go", v[10] != 0)
		b := NewLineBase(MakePos(f, uint(v[2]), uint(v[3])), "other.go", v[10] == 0, uint(v[4]), uint(v[5]))
		d := NewLineBase(MakePos(b, uint(v[2]), uint(v[3])), "other.go", false, uint(v[4]), uint(v[5]))
		e := NewLineBase(MakePos(nil, uint(v[2]), uint(v[3])), "é.go", true, uint(v[4]), uint(v[5]))
		bases := []*PosBase{nil, f, b, d, e}
		id := func(base *PosBase) int {
			for i, candidate := range bases {
				if base == candidate {
					return i
				}
			}
			t.Fatal("unexpected source position base")
			return -1
		}
		position := func(i, line, col uint64) Pos {
			base := bases[i]
			if i >= 2 {
				line += uint64(base.pos.line)
				col += uint64(base.pos.col)
			}
			return MakePos(base, uint(line), uint(col))
		}
		p, q := position(v[0], v[6], v[7]), position(v[1], v[8], v[9])
		chosen := bases[v[0]]
		anchor := chosen.Pos()
		names := []string{"", "main.go", "other.go", "é.go"}
		raw := position_{names[v[12]], uint(v[6]), uint(v[7])}
		got := fmt.Sprintf("%d|%d:%d:%d:%s:%d:%d:%t|%t|%d:%d:%d|%s|%d|%d|%t|%s|%s|%d",
			sat32(uint(v[11])), id(f.pos.base), f.pos.line, f.pos.col, f.filename, f.line, f.col, f.trimmed,
			chosen.IsFileBase(), id(anchor.base), anchor.line, anchor.col, chosen.Filename(), chosen.Line(),
			chosen.Col(), chosen.Trimmed(), raw.String(), p.String(), p.Cmp(q))
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
