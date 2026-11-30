package objw

import (
	"bufio"
	"bytes"
	"cmd/compile/internal/base"
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/objabi"
	"cmd/internal/sys"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanObjectDataWrites(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_OBJECT_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	saved, ptrSize := base.Ctxt, types.PtrSize
	defer func() { base.Ctxt = saved; types.PtrSize = ptrSize }()
	kinds := []objabi.SymKind{objabi.Sxxx, objabi.SBSS, objabi.SNOPTRBSS, objabi.SDATA, objabi.SNOPTRDATA}
	for row := 0; ; row++ {
		var c struct {
			Offset, Width, PtrSize, Size, Kind int
			Value                              uint64
			Big                                bool
			Data                               []byte
			Want                               string
		}
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned symbol data writer rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		var order binary.ByteOrder = binary.LittleEndian
		if c.Big {
			order = binary.BigEndian
		}
		base.Ctxt = &obj.Link{Pkgpath: "fixture_test", Arch: &obj.LinkArch{Arch: &sys.Arch{ByteOrder: order, PtrSize: c.PtrSize}}}
		types.PtrSize = c.PtrSize
		observe := func(off int, fn func(*obj.LSym, int) int) string {
			s := &obj.LSym{Name: "fixture.data", Type: kinds[c.Kind], P: bytes.Clone(c.Data), Size: int64(c.Size)}
			next := fn(s, off)
			kind := -1
			for i, value := range kinds {
				if s.Type == value {
					kind = i
					break
				}
			}
			if len(s.R) != 0 {
				t.Fatal("ordinary data write introduced a relocation")
			}
			cells := make([]string, len(s.P))
			for i, b := range s.P {
				cells[i] = strconv.Itoa(int(b))
			}
			return fmt.Sprintf("%d:%d:%d:%s", next, s.Size, kind, strings.Join(cells, ","))
		}
		align := func(width int) int { return c.Offset / width * width }
		got := strings.Join([]string{
			observe(c.Offset, func(s *obj.LSym, n int) int { return Uint8(s, n, uint8(c.Value)) }),
			observe(align(2), func(s *obj.LSym, n int) int { return Uint16(s, n, uint16(c.Value)) }),
			observe(align(4), func(s *obj.LSym, n int) int { return Uint32(s, n, uint32(c.Value)) }),
			observe(align(c.PtrSize), func(s *obj.LSym, n int) int { return Uintptr(s, n, c.Value) }),
			observe(align(c.Width), func(s *obj.LSym, n int) int { return UintN(s, n, c.Value, c.Width) }),
			observe(c.Offset, func(s *obj.LSym, n int) int { return Bool(s, n, c.Value%2 != 0) }),
			observe(c.Offset, func(s *obj.LSym, n int) int { return Uvarint(s, n, c.Value) }),
		}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
