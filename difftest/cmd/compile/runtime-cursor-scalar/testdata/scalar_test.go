package rttype

import (
	"cmd/compile/internal/base"
	"cmd/compile/internal/typecheck"
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/objabi"
	"cmd/internal/sys"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

func TestGoLeanRuntimeCursorScalar(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_CURSOR_SCALAR"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	oldContext, oldPointerSize := base.Ctxt, types.PtrSize
	defer func() {
		base.Ctxt, types.PtrSize = oldContext, oldPointerSize
	}()
	types.PtrSize, types.RegSize, types.MaxWidth = 8, 8, 1<<50
	base.Ctxt = &obj.Link{Arch: &obj.LinkArch{Arch: &sys.Arch{Alignment: 8}}}
	typecheck.InitUniverse()
	kinds := []types.Kind{types.TBOOL, types.TUINT8, types.TUINT16,
		types.TUINT32, types.TINT32, types.TINT, types.TUINTPTR}
	for row := 0; ; row++ {
		var c struct {
			Operation, PointerBytes, Offset, Size int
			BigEndian                             bool
			Value                                 uint64
			Initial                               []byte
			Want                                  string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned scalar cursor writes", row)
				return
			}
			t.Fatal(err)
		}
		order := binary.ByteOrder(binary.LittleEndian)
		if c.BigEndian {
			order = binary.BigEndian
		}
		types.PtrSize = c.PointerBytes
		base.Ctxt = &obj.Link{Arch: &obj.LinkArch{Arch: &sys.Arch{ByteOrder: order}}}
		base.Ctxt.DiagFunc = func(format string, args ...any) { t.Fatalf(format, args...) }
		sym := &obj.LSym{Type: objabi.SDATA, P: slices.Clone(c.Initial), Size: int64(c.Size)}
		cursor := Cursor{lsym: sym, typ: types.Types[kinds[c.Operation]], offset: int64(c.Offset)}
		switch c.Operation {
		case 0:
			cursor.WriteBool(c.Value != 0)
		case 1:
			cursor.WriteUint8(uint8(c.Value))
		case 2:
			cursor.WriteUint16(uint16(c.Value))
		case 3:
			cursor.WriteUint32(uint32(c.Value))
		case 4:
			cursor.WriteInt32(int32(c.Value))
		case 5:
			cursor.WriteInt(int64(c.Value))
		case 6:
			cursor.WriteUintptr(c.Value)
		}
		if got := fmt.Sprintf("%d:%x", sym.Size, sym.P); got != c.Want {
			t.Fatalf("row %d %+v got %s", row, c, got)
		}
	}
}
