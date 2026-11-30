package logopt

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
)

func TestGoLeanLogoptMetadata(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_LOGOPT_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	ctxt := new(obj.Link)
	files := []*src.PosBase{src.NewFileBase("a.go", "/a.go"), src.NewFileBase("b.go", "/b.go")}
	save := Format
	defer func() { Format = save }()
	for row := 0; ; row++ {
		var c struct {
			Format, A, AL, AC, B, BL, BC, Size, I, J int
			Pass                                     []byte
			Want                                     string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row != 0 {
				t.Logf("%d pinned metadata rows", row)
				return
			}
			t.Fatal(err)
		}
		Format = logFormat(c.Format)
		p, q := src.MakePos(files[c.A], uint(c.AL), uint(c.AC)), src.MakePos(files[c.B], uint(c.BL), uint(c.BC))
		a, b := ctxt.PosTable.XPos(p), ctxt.PosTable.XPos(q)
		args := []any{7}
		value := NewLoggedOpt(a, b, "w", string(c.Pass), "f", args...)
		if value == NewLoggedOpt(a, b, "w", string(c.Pass), "f", args...) || value.pos != a || value.lastPos != b || value.what != "w" || value.functionName != "f" || len(value.target) != 1 || value.target[0] != 7 {
			t.Fatal("unexpected diagnostic metadata or identity")
		}
		args[0] = 11
		if value.target[0] != 11 {
			t.Fatal("argument slice lost backing identity")
		}
		list := make([]*LoggedOpt, c.Size)
		ids := make(map[*LoggedOpt]int, c.Size)
		for i := range list {
			if i%2 == 0 {
				list[i] = NewLoggedOpt(a, b, "", "", "")
			} else {
				list[i] = NewLoggedOpt(b, a, "", "", "")
			}
			ids[list[i]] = i
		}
		order := byPos{ctxt, list}
		less := "-"
		if c.Size > 0 {
			less = strconv.FormatBool(order.Less(c.I, c.J))
			order.Swap(c.I, c.J)
		}
		cells := make([]string, len(list))
		for i, entry := range list {
			cells[i] = strconv.Itoa(ids[entry])
		}
		pass := make([]string, len(value.compilerPass))
		for i := range pass {
			pass[i] = strconv.Itoa(int(value.compilerPass[i]))
		}
		r := newRange(p, q)
		got := fmt.Sprintf("%s|%s|%d|%s|%s|%d,%d,%d,%d", metadataEnabled(), strings.Join(pass, ","), order.Len(), less, strings.Join(cells, ","),
			r.Start.Line, r.Start.Character, r.End.Line, r.End.Character)
		if got != c.Want {
			t.Fatalf("row %d: native %q expected %q", row, got, c.Want)
		}
	}
}

func metadataEnabled() (result string) {
	defer func() {
		if r := recover(); r != nil {
			if r != "Unexpected optimizer-logging level" {
				panic(r)
			}
			result = "panic"
		}
	}()
	return strconv.FormatBool(Enabled())
}
