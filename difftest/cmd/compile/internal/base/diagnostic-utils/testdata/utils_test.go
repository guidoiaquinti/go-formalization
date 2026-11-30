package base

import (
	"bufio"
	"cmd/internal/obj"
	"cmd/internal/src"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

func TestGoLeanBaseDiagnosticUtils(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_BASE_DIAGNOSTICS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	old := Ctxt
	Ctxt = new(obj.Link)
	defer func() { Ctxt = old }()
	bases := []*src.PosBase{src.NewFileBase("b.go", "/b.go"), src.NewFileBase("a.go", "/a.go"), src.NewFileBase("b.go", "/b.go")}
	for _, b := range bases {
		Ctxt.PosTable.XPos(src.MakePos(b, 1, 1))
	}
	for row := 0; ; row++ {
		var c struct {
			V    [9]int
			A, B []byte
			Want string
		}
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned diagnostic utility rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		v := c.V
		p, q := src.MakePos(bases[v[0]], uint(v[1]), uint(v[2])), src.MakePos(bases[v[3]], uint(v[4]), uint(v[5]))
		x, y := Ctxt.PosTable.XPos(p), Ctxt.PosTable.XPos(q)
		same := sameline(x, y)
		a, b := string(c.A), string(c.B)
		prefix := commonPrefix(a, b)
		if len(prefix) > 0 && unsafe.StringData(prefix) != unsafe.StringData(a) {
			t.Fatalf("row %d: prefix lost first input backing", row)
		}
		cells := make([]string, len(prefix))
		for i := range cells {
			cells[i] = strconv.Itoa(int(prefix[i]))
		}
		pos := [2]src.XPos{x, y}
		order := make(byPos, v[6])
		for i := range order {
			order[i] = errorMsg{pos: pos[i%2], msg: strconv.Itoa(i)}
		}
		less := "-"
		if len(order) > 0 {
			less = strconv.FormatBool(order.Less(v[7], v[8]))
			order.Swap(v[7], v[8])
		}
		ids := make([]string, len(order))
		for i, e := range order {
			ids[i] = e.msg
			id, err := strconv.Atoi(e.msg)
			if err != nil || id < 0 || id >= len(order) || e.pos != pos[id%2] {
				t.Fatalf("row %d: invalid moved diagnostic record", row)
			}
		}
		got := fmt.Sprintf("%s|%t|%t|%d|%s|%s", strings.Join(cells, ","), isnumber(a), same, order.Len(), less, strings.Join(ids, ","))
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
