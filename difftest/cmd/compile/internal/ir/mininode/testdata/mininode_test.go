package ir

import (
	"bufio"
	"cmd/internal/src"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanIRMiniNode(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_MININODE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	ops := []Op{ONAME, OLITERAL, OADD, ORETURN}
	opID := func(op Op) int {
		for i, x := range ops {
			if x == op {
				return i
			}
		}
		t.Fatal("invalid op")
		return -1
	}
	var source src.PosTable
	b := src.NewFileBase("a.go", "/a.go")
	other := src.NewFileBase("b.go", "/b.go")
	positions := []src.XPos{{}, source.XPos(src.MakePos(b, 7, 2)), source.XPos(src.MakePos(b, 7, 3)),
		source.XPos(src.MakePos(other, 7, 2))}
	positionID := func(p src.XPos) int {
		for i, x := range positions {
			if x == p {
				return i
			}
		}
		t.Fatal("invalid position")
		return -1
	}
	state := func(n miniNode) string {
		return fmt.Sprintf("%d,%d,%d,%d", opID(n.op), positionID(n.pos), n.esc, n.bits)
	}
	for row := 0; ; row++ {
		var c struct {
			V    [8]int
			Want string
		}
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned miniNode rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		v := c.V
		n := miniNode{op: ops[v[0]], pos: positions[v[1]], esc: uint16(v[2]), bits: bitset8(v[3])}
		pos, esc, tc, walked := n, n, n, n
		pos.SetPos(positions[v[4]])
		esc.SetEsc(uint16(v[5]))
		tc.SetTypecheck(uint8(v[6]))
		walked.SetWalked(v[7] != 0)
		initial := n.Init()
		if initial == nil || cap(initial) != 0 {
			t.Fatalf("row %d: unexpected empty init slice", row)
		}
		got := strings.Join([]string{fmt.Sprint(opID(n.Op())), fmt.Sprint(positionID(n.Pos())), state(pos),
			fmt.Sprint(n.Esc()), state(esc), fmt.Sprint(n.Typecheck()), state(tc), fmt.Sprint(n.Walked()),
			state(walked), fmt.Sprint(len(initial)), fmt.Sprint(n.Type() == nil), fmt.Sprint(n.Sym() == nil)}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
