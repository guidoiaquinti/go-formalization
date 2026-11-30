package rttype

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"

	"cmd/compile/internal/base"
	"cmd/compile/internal/typecheck"
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/src"
	"cmd/internal/sys"
)

func TestGoLeanRuntimeCursor(t *testing.T) {
	types.PtrSize = 8
	types.RegSize = 8
	types.MaxWidth = 1 << 50
	base.Ctxt = &obj.Link{Arch: &obj.LinkArch{Arch: &sys.Arch{Alignment: 8}}}
	typecheck.InitUniverse()
	pkg := types.NewPkg("fixture", "fixture")
	u8, u16, u32, u64 := types.Types[types.TUINT8], types.Types[types.TUINT16], types.Types[types.TUINT32], types.Types[types.TUINT64]
	fields := []string{"Byte", "Wide", "Small"}
	s := types.NewStruct([]*types.Field{
		types.NewField(src.NoXPos, pkg.Lookup(fields[0]), u8),
		types.NewField(src.NoXPos, pkg.Lookup(fields[1]), u64),
		types.NewField(src.NoXPos, pkg.Lookup(fields[2]), u16),
	})
	types.CalcSize(s)
	specimens := []*types.Type{u8, u16, u32, u64, s}
	syms := []*obj.LSym{nil, {Name: "z"}, {Name: "z"}}
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_CURSOR"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Offset                                     int64
			Symbol, Tag, Index, Count, NewCount, Field int
			Want                                       string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		e := specimens[c.Tag]
		at := types.NewArray(e, int64(c.Count))
		root := NewCursor(syms[c.Symbol], c.Offset, at)
		structure := NewCursor(syms[c.Symbol], c.Offset, s)
		arr := NewArrayCursor(syms[c.Symbol], c.Offset, e, c.Count)
		mod, next := root.ModifyArray(c.NewCount)
		wire := func(c Cursor) string {
			symbol, tag := -1, -1
			for i, x := range syms {
				if x == c.lsym {
					symbol = i
					break
				}
			}
			for i, x := range specimens {
				if x == c.typ {
					tag = i
					break
				}
			}
			if c.typ == at {
				tag = 5
			}
			return fmt.Sprintf("%d,%d,%d", symbol, c.offset, tag)
		}
		aw := func(a ArrayCursor) string { return fmt.Sprintf("%s,%d", wire(a.c), a.n) }
		got := fmt.Sprintf("%s|%s|%s|%s|%s|%s,%d", wire(root), wire(structure.Field(fields[c.Field])),
			wire(root.Elem(int64(c.Index))), aw(arr), wire(arr.Elem(c.Index)), aw(mod), next)
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q Lean %q", i, c, got, c.Want)
		}
	}
}
