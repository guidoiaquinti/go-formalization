package dwarfgen

import (
	"bufio"
	"cmd/compile/internal/ir"
	"cmd/internal/dwarf"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanDwarfMetadata(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_DWARF_METADATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	ranges := func(xs [][2]int64) []dwarf.Range {
		out := make([]dwarf.Range, len(xs))
		for i, x := range xs {
			out[i] = dwarf.Range{Start: x[0], End: x[1]}
		}
		return out
	}
	for row := 0; ; row++ {
		var c struct {
			Sort              bool
			Parents, Children [][2]int64
			Query             [2]int64
			Entries           [][2]int64
			I, J              int
			Want              string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned DWARF metadata rows", row)
				return
			}
			t.Fatal(err)
		}
		var got string
		if c.Sort {
			identity := make(map[*dwarf.Var]int)
			makeEntries := func() ([]*dwarf.Var, []ir.ScopeID) {
				vars := make([]*dwarf.Var, len(c.Entries))
				scopes := make([]ir.ScopeID, len(c.Entries))
				for i, v := range c.Entries {
					vars[i] = &dwarf.Var{StackOffset: int32(v[1])}
					scopes[i] = ir.ScopeID(v[0])
					identity[vars[i]] = i
				}
				return vars, scopes
			}
			after := func(v []*dwarf.Var, s []ir.ScopeID) string {
				out := make([]string, len(v))
				for i := range v {
					out[i] = fmt.Sprintf("%d:%d:%d", identity[v[i]], s[i], v[i].StackOffset)
				}
				return strings.Join(out, ",")
			}
			plain, scopes := makeEntries()
			off, offScopes := makeEntries()
			p := varsByScope{vars: plain, scopes: scopes}
			o := varsByScopeAndOffset{vars: off, scopes: offScopes}
			got = fmt.Sprintf("%d|%d|", p.Len(), o.Len())
			if len(plain) == 0 {
				got += "-"
			} else {
				pl, ol := p.Less(c.I, c.J), o.Less(c.I, c.J)
				p.Swap(c.I, c.J)
				o.Swap(c.I, c.J)
				got += fmt.Sprintf("%t|%t|%s|%s", pl, ol, after(plain, scopes), after(off, offScopes))
			}
		} else {
			parents := ranges(c.Parents)
			ok, msg := rangesContains(parents, dwarf.Range{Start: c.Query[0], End: c.Query[1]})
			all, allMsg := rangesContainsAll(parents, ranges(c.Children))
			got = fmt.Sprintf("%t|%s|%t|%s", ok, msg, all, allMsg)
		}
		if got != c.Want {
			t.Fatalf("row %d %+v: pinned Go %q", row, c, got)
		}
	}
}
