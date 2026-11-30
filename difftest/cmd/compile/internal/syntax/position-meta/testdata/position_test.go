package syntax

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanSyntaxPositionMetadata(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_SYNTAX_POSITIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for row := 0; ; row++ {
		var c struct {
			V    [8]uint64
			Want string
		}
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned syntax position rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		v := c.V
		a := NewFileBase("original.go")
		b := NewLineBase(MakePos(a, uint(v[1]), uint(v[2])), "mapped.go", v[7] != 0, uint(v[3]), uint(v[4]))
		d := NewLineBase(MakePos(b, uint(v[1]), uint(v[2])), "nested.go", v[7] == 0, uint(v[3]), uint(v[4]))
		e := NewLineBase(MakePos(nil, uint(v[1]), uint(v[2])), "detached.go", false, uint(v[3]), uint(v[4]))
		bases := []*PosBase{nil, a, b, d, e}
		id := func(base *PosBase) int {
			for idx, candidate := range bases {
				if candidate == base {
					return idx
				}
			}
			t.Fatal("unexpected base identity")
			return -1
		}
		// Read the raw record for constructor observations, independently of the getters.
		positionWire := func(p Pos) string { return fmt.Sprintf("%d:%d:%d", id(p.base), p.line, p.col) }
		baseWire := func(p *PosBase) string {
			return fmt.Sprintf("%s:%s:%d:%d:%t", positionWire(p.pos), p.filename, p.line, p.col, p.trimmed)
		}
		line, col := uint(v[5]), uint(v[6])
		base := bases[v[0]]
		if v[0] >= 2 {
			line += uint(base.pos.line)
			col += uint(base.pos.col)
		}
		p := MakePos(base, line, col)
		n := func(x uint) string { return strconv.FormatUint(uint64(x), 10) }
		got := strings.Join([]string{positionWire(p), positionWire(p.Pos()), strconv.FormatBool(p.IsKnown()), strconv.Itoa(id(p.Base())),
			n(p.Line()), n(p.Col()), strconv.Itoa(id(p.FileBase())), p.RelFilename(), n(p.RelLine()), n(p.RelCol()), baseWire(a),
			strings.Join([]string{baseWire(b), baseWire(d), baseWire(e)}, "/")}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
