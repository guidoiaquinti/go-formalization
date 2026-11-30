package ir

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

type goLeanInitView struct{ ID, Len, Cap int }
type goLeanInitRow struct {
	A, B goLeanInitView
	Tag  int
	Want string
}

func goLeanNodes(v goLeanInitView) Nodes {
	if v.ID == 0 {
		return nil
	}
	return make(Nodes, v.Len, v.Cap)
}

type goLeanInitNode interface {
	Init() Nodes
	SetInit(Nodes)
	PtrInit() *Nodes
}

func goLeanMiniInit(t *testing.T, n goLeanInitNode, field *Nodes, op func() Op, r goLeanInitRow) string {
	a, b := goLeanNodes(r.A), goLeanNodes(r.B)
	wire := func(s Nodes) string {
		id := 0
		if s != nil {
			id = 1
			if cap(s) > 0 {
				cell := &s[:cap(s)][0]
				switch {
				case cap(a) > 0 && cell == &a[:cap(a)][0]:
					id = 2
				case cap(b) > 0 && cell == &b[:cap(b)][0]:
					id = 3
				default:
					t.Fatal("unexpected backing array")
				}
			}
		}
		return fmt.Sprintf("%d:%d:%d", id, len(s), cap(s))
	}
	*field = a
	got := wire(n.Init())
	n.SetInit(b)
	stored, setTag := wire(*field), op()
	*field = a
	ptr := n.PtrInit()
	if ptr != field {
		t.Fatal("initializer pointer does not designate the backing field")
	}
	tag, before := op(), wire(*ptr)
	*ptr = b
	return fmt.Sprintf("%s/%s/%d/%d/%s/%s/%d", got, stored, int(setTag), int(tag), before, wire(*field), int(op()))
}

func TestGoLeanMiniInit(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_IR_MINI_INIT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	d := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var r goLeanInitRow
		if err := d.Decode(&r); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned mini initializer rows", i)
				return
			}
			t.Fatal(err)
		}
		var e miniExpr
		var s miniStmt
		e.op, s.op = Op(r.Tag), Op(r.Tag)
		got := goLeanMiniInit(t, &e, &e.init, e.Op, r) + "/" + goLeanMiniInit(t, &s, &s.init, s.Op, r)
		if got != r.Want {
			t.Fatalf("row %d got %q, want %q", i, got, r.Want)
		}
	}
}
