package types

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanInterfaceMetadata(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INTERFACE_METADATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	pkg := NewPackage("example.com/metadata", "metadata")
	first := NewNamed(NewTypeName(1, pkg, "First", nil), &emptyInterface, nil)
	second := NewNamed(NewTypeName(2, pkg, "Second", nil), Typ[String], nil)
	alias := NewAlias(NewTypeName(3, pkg, "Alias", nil), first)
	embedObjects := []Type{nil, first, second, Typ[Int], alias}
	ids := make(map[Type]int)
	for i, v := range embedObjects {
		ids[v] = i
	}
	list := func(values []int) string {
		out := make([]string, len(values))
		for i, v := range values {
			out[i] = strconv.Itoa(v)
		}
		return strings.Join(out, ",")
	}
	for i := 0; ; i++ {
		var c struct {
			Old, Mask, Quota, Mark int
			Methods, Embeds        []int
			Want                   string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned interface metadata rows", i)
				return
			}
			t.Fatal(err)
		}
		methodNames := []string{"", "Zulu", "Alpha", "Mu"}
		existing := &Interface{complete: true}
		methods := make([]*Func, len(c.Methods))
		type methodInfo struct {
			id       int
			receiver *Var
		}
		info := make(map[*Func]methodInfo)
		for j, id := range c.Methods {
			pos := token.Pos(10 + id)
			var recv *Var
			if c.Mask&(1<<(id-1)) != 0 {
				recv = NewVar(pos, pkg, "previous", existing)
			}
			m := NewFunc(pos, pkg, methodNames[id], NewSignatureType(recv, nil, nil, nil, nil, false))
			methods[j] = m
			info[m] = methodInfo{id, recv}
		}
		var view *Interface
		if c.Old != 0 {
			embeds := make([]*Named, len(c.Embeds))
			for j, id := range c.Embeds {
				embeds[j] = embedObjects[id].(*Named)
			}
			view = NewInterface(methods, embeds)
		} else {
			embeds := make([]Type, len(c.Embeds))
			for j, id := range c.Embeds {
				embeds[j] = embedObjects[id]
			}
			view = NewInterfaceType(methods, embeds)
			if len(embeds) > 0 && &view.embeddeds[0] != &embeds[0] {
				t.Fatal("constructor changed embedded slice backing")
			}
		}
		identity := 2
		if view == &emptyInterface {
			identity = 1
		}
		if !view.complete || len(methods) > 0 && &view.methods[0] != &methods[0] {
			t.Fatal("constructor changed completion or method backing")
		}
		var sorted, receivers, methodSeq, embedSeq []int
		for _, m := range methods {
			item, ok := info[m]
			if !ok {
				t.Fatal("constructor changed method identity")
			}
			sorted = append(sorted, item.id)
			recv := m.Type().(*Signature).Recv()
			switch {
			case item.receiver != nil && recv == item.receiver:
				receivers = append(receivers, 3)
			case item.receiver == nil && recv != nil && recv.Pos() == m.Pos() && recv.Pkg() == pkg && recv.Name() == "" && recv.Type() == view:
				receivers = append(receivers, identity)
			default:
				t.Fatal("constructor changed receiver unexpectedly")
			}
		}
		mc, ec := view.NumExplicitMethods(), view.NumEmbeddeds()
		method, embedding, named := 0, 0, 0
		if mc > 0 {
			method = info[view.ExplicitMethod(c.Quota%mc)].id
		}
		if ec > 0 {
			embedding = ids[view.EmbeddedType(c.Quota%ec)]
			if n := view.Embedded(c.Quota % ec); n != nil {
				named = ids[n]
			}
		}
		mSeq, eSeq := view.ExplicitMethods(), view.EmbeddedTypes()
		if c.Quota > 0 {
			mSeq(func(m *Func) bool { methodSeq = append(methodSeq, info[m].id); return len(methodSeq) < c.Quota })
			eSeq(func(v Type) bool { embedSeq = append(embedSeq, ids[v]); return len(embedSeq) < c.Quota })
		}
		before := view.IsImplicit()
		if c.Mark != 0 && view != &emptyInterface {
			view.MarkImplicit()
		}
		under := 0
		if view.Underlying() == view {
			under = identity
		}
		got := fmt.Sprintf("%d:%d:%t:%t|%d:%d:%s:%s:%s|%d:%d:%d:%s", identity, under, before, view.IsImplicit(),
			mc, method, list(methodSeq), list(sorted), list(receivers), ec, embedding, named, list(embedSeq))
		if got != c.Want {
			t.Fatalf("row %d %+v yielded %q", i, c, got)
		}
	}
}
