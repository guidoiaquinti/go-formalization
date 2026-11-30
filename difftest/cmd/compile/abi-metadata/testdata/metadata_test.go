package abi

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanABIMetadata(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ABI_METADATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Values [12]int
			Want   string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows", i)
				return
			}
			t.Fatal(err)
		}
		v := row.Values
		c := NewABIConfig(v[0], v[1], int64(v[2]), uint8(v[3]))
		r := ABIParamResultInfo{config: c, inRegistersUsed: v[5], outRegistersUsed: v[6], offsetToSpillArea: int64(v[7]), spillAreaSize: int64(v[8])}
		stack := ABIParamAssignment{offset: int32(v[9])}
		regs := stack
		regs.Registers = []RegIndex{0}
		identity := 0
		if r.Config() == c {
			identity = 1
		}
		got := strings.Join([]string{
			fmt.Sprintf("%d,%d,%d,%d", c.regAmounts.intRegs, c.regAmounts.floatRegs, c.offsetForLocals, c.which),
			fmt.Sprint(int(c.Which())), fmt.Sprint(c.LocalsOffset()), fmt.Sprint(c.FloatIndexFor(RegIndex(v[4]))),
			fmt.Sprint(identity), fmt.Sprint(r.InRegistersUsed()), fmt.Sprint(r.OutRegistersUsed()),
			fmt.Sprint(r.SpillAreaOffset()), fmt.Sprint(r.SpillAreaSize()), fmt.Sprint(r.ArgWidth()),
			fmt.Sprintf("%d,%d", stack.FrameOffset(&r), regs.FrameOffset(&r)), fmt.Sprint(alignTo(int64(v[10]), v[11])),
		}, "|")
		if got != row.Want {
			t.Fatalf("row %d %v: Go %q, Lean %q", i, v, got, row.Want)
		}
	}
}
