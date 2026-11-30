package syntax

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

type goLeanFragment struct {
	Index    uint32
	Nullable bool
	Links    []uint32
}

func (f goLeanFragment) native() frag {
	var exits patchList
	if len(f.Links) > 0 {
		exits = patchList{f.Links[0], f.Links[len(f.Links)-1]}
	}
	return frag{f.Index, exits, f.Nullable}
}

type goLeanFragmentFixture struct {
	Start, NumCap int
	Left, Right   goLeanFragment
	Nongreedy     bool
	Op            uint8
	Code          []Inst
	Want          string
}

func TestGoLeanCompilerFragments(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_COMPILER_FRAGMENTS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for n := 0; ; n++ {
		var row goLeanFragmentFixture
		if err := decoder.Decode(&row); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		left, right := row.Left.native(), row.Right.native()
		var receipts []string
		for _, operation := range []func(*compiler) frag{
			func(c *compiler) frag { return c.cat(left, right) },
			func(c *compiler) frag { return c.alt(left, right) },
			func(c *compiler) frag { return c.quest(left, row.Nongreedy) },
			func(c *compiler) frag { return c.loop(left, row.Nongreedy) },
			func(c *compiler) frag { return c.star(left, row.Nongreedy) },
			func(c *compiler) frag { return c.plus(left, row.Nongreedy) },
			func(c *compiler) frag { return c.empty(EmptyOp(row.Op)) },
		} {
			c := compiler{p: &Prog{Start: row.Start, NumCap: row.NumCap, Inst: slices.Clone(row.Code)}}
			f := operation(&c)
			var wire strings.Builder
			fmt.Fprintf(&wire, ":%d,%d,%d,%t:%d,%d:", f.i, f.out.head, f.out.tail, f.nullable, c.p.Start, c.p.NumCap)
			for j, i := range c.p.Inst {
				if j > 0 {
					wire.WriteByte(';')
				}
				fmt.Fprintf(&wire, "%d,%d,%d", i.Op, i.Out, i.Arg)
			}
			receipts = append(receipts, wire.String())
		}
		if got := strings.Join(receipts, "|"); got != row.Want {
			t.Fatalf("row %d %+v: Go %q", n, row, got)
		}
	}
}
