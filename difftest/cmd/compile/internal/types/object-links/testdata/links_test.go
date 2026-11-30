package types

import (
	"cmd/internal/src"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

type goLeanTypeLinkObject struct {
	symbol                        *Sym
	position                      src.XPos
	symCalls, posCalls, typeCalls int
}

func (o *goLeanTypeLinkObject) Sym() *Sym     { o.symCalls++; return o.symbol }
func (o *goLeanTypeLinkObject) Pos() src.XPos { o.posCalls++; return o.position }
func (o *goLeanTypeLinkObject) Type() *Type   { o.typeCalls++; return nil }

func goLeanLinkIdentity[T comparable](values []T, target T) int {
	for id, value := range values {
		if value == target {
			return id
		}
	}
	return -1
}

func TestGoLeanTypeLinks(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TYPE_OBJECT_LINKS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	symbols := []*Sym{nil, {Name: "same"}, {Name: "same"}}
	var table src.PosTable
	one := src.NewFileBase("one.go", "/one.go")
	two := src.NewFileBase("two.go", "/two.go")
	positions := []src.XPos{src.NoXPos, table.XPos(src.MakePos(one, 3, 5)), table.XPos(src.MakePos(two, 3, 5))}
	for i := 0; ; i++ {
		var r struct {
			Object, Underlying, Symbol, Position int
			Want                                 string
		}
		if err := d.Decode(&r); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned type object-link rows", i)
				return
			}
			t.Fatal(err)
		}
		typ := Type{kind: TINT}
		links := []*Type{nil, &typ, {kind: TINT}, {kind: TINT}}
		a := goLeanTypeLinkObject{symbol: symbols[r.Symbol], position: positions[r.Position]}
		b := a
		objects := []Object{nil, &a, &b}
		typ.obj, typ.underlying = objects[r.Object], links[r.Underlying]
		object := goLeanLinkIdentity(objects, typ.Obj())
		underlying := goLeanLinkIdentity(links, typ.Underlying())
		if a.symCalls+a.posCalls+a.typeCalls+b.symCalls+b.posCalls+b.typeCalls != 0 {
			t.Fatalf("row %d triggered object methods while getting stored links", i)
		}
		sym := goLeanLinkIdentity(symbols, typ.Sym())
		if a.posCalls+b.posCalls+a.typeCalls+b.typeCalls != 0 {
			t.Fatalf("row %d unexpected methods called by Sym", i)
		}
		symCalls := a.symCalls + b.symCalls
		pos := goLeanLinkIdentity(positions, typ.Pos())
		if a.symCalls+b.symCalls != symCalls || a.typeCalls+b.typeCalls != 0 {
			t.Fatalf("row %d unexpected methods called by Pos", i)
		}
		if r.Object != 1 && a.symCalls+a.posCalls != 0 || r.Object != 2 && b.symCalls+b.posCalls != 0 {
			t.Fatalf("row %d dispatched to an object other than the stored one", i)
		}
		got := fmt.Sprintf("%d/%d/%d:%d/%d:%d", object, underlying, sym, symCalls, pos, a.posCalls+b.posCalls)
		if got != r.Want {
			t.Fatalf("row %d got %q, want %q", i, got, r.Want)
		}
	}
}
