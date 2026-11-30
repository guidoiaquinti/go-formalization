package typebits

import (
	"cmd/compile/internal/base"
	"cmd/compile/internal/bitvec"
	"cmd/compile/internal/typecheck"
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/src"
	"cmd/internal/sys"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanTypeBitsLayout(t *testing.T) {
	types.PtrSize = 8
	types.RegSize = 8
	types.MaxWidth = 1 << 50
	base.Ctxt = &obj.Link{Arch: &obj.LinkArch{Arch: &sys.Arch{Alignment: 1}}}
	typecheck.InitUniverse()
	cache := map[[2]int]*types.Type{}
	f, err := os.Open(os.Getenv("GOLEAN_TYPEBITS_LAYOUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Tag, Count, Offset, Unchecked int
			Initial                       uint64
			Want                          string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows", i)
				return
			}
			t.Fatal(err)
		}
		key := [2]int{row.Tag, row.Count}
		typ := cache[key]
		if typ == nil {
			typ = layoutFixture(row.Tag, row.Count)
			cache[key] = typ
		}
		observe := func(mark func(*types.Type, int64, bitvec.BitVec)) uint64 {
			bitmap := bitvec.New(64)
			bitmap.B[0], bitmap.B[1] = uint32(row.Initial), uint32(row.Initial>>32)
			mark(typ, int64(row.Offset), bitmap)
			return uint64(bitmap.B[0]) | uint64(bitmap.B[1])<<32
		}
		checked := "-"
		if row.Unchecked == 0 {
			checked = strconv.FormatUint(observe(Set), 10)
		}
		skip := observe(SetNoCheck)
		core := observe(func(typ *types.Type, off int64, bv bitvec.BitVec) { set(typ, off, bv, row.Unchecked != 0) })
		got := fmt.Sprintf("%s|%d|%d", checked, skip, core)
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
}

func layoutFixture(tag, count int) *types.Type {
	integer := types.Types[types.TINT]
	character := types.Types[types.TUINT8]
	ptr := types.NewPtr(integer)
	str := types.Types[types.TSTRING]
	emptyInterface := types.NewInterface(nil)
	slice := types.NewSlice(integer)
	array := func(elem *types.Type) *types.Type { return types.NewArray(elem, int64(count)) }
	structure := func(items ...*types.Type) *types.Type {
		fields := make([]*types.Field, len(items))
		for i, typ := range items {
			fields[i] = types.NewField(src.NoXPos, nil, typ)
		}
		return types.NewStruct(fields)
	}
	switch tag {
	case 0:
		return integer
	case 1:
		return ptr
	case 2:
		return types.Types[types.TUNSAFEPTR]
	case 3:
		return types.NewSignature(nil, nil, nil)
	case 4:
		return types.NewChan(integer, types.Cboth)
	case 5:
		return types.NewMap(integer, integer)
	case 6:
		return str
	case 7:
		return emptyInterface
	case 8:
		return slice
	case 9:
		return array(emptyInterface)
	case 10:
		return structure(character, ptr)
	case 11:
		return array(structure(str, ptr))
	case 12:
		return array(structure())
	case 13:
		nonHeap := structure(integer)
		nonHeap.SetNotInHeap(true)
		return types.NewPtr(nonHeap)
	default:
		return structure(types.NewArray(emptyInterface, 2), slice, str)
	}
}
