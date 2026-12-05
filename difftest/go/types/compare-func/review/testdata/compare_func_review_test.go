package types

import (
	"go/token"
	"runtime"
	"testing"
)

func TestGoLeanCompareFuncReview(t *testing.T) {
	sig := NewSignatureType(nil, nil, nil, nil, nil, false)
	raw := NewPackage("p/\xff", "alpha")
	unicode := NewPackage("p/é", "omega")
	duplicate := NewPackage("p/é", "distinct")
	makeFunc := func(pkg *Package, name string) *Func {
		return NewFunc(token.NoPos, pkg, name, sig)
	}
	exported := makeFunc(raw, "Ω")
	hidden := makeFunc(unicode, "a")
	rawHidden := makeFunc(raw, "a")
	samePath := makeFunc(duplicate, "a")
	for _, w := range []struct {
		left, right *Func
		want        int
	}{
		{exported, hidden, -1},
		{hidden, exported, 1},
		{rawHidden, hidden, 1},
		{hidden, samePath, 0},
		{exported, makeFunc(unicode, "Ω"), 0},
		{hidden, makeFunc(raw, "ab"), -1},
		{hidden, hidden, 0},
	} {
		if got := compareFunc(w.left, w.right); got != w.want {
			t.Errorf("compareFunc(%v, %v) = %d, want %d", w.left, w.right, got, w.want)
		}
	}
	for _, pair := range [][2]*Func{{nil, hidden}, {hidden, nil}, {nil, nil}} {
		func() {
			defer func() {
				if raised := recover(); raised == nil {
					t.Error("comparison with nil function did not panic")
				} else if _, ok := raised.(runtime.Error); !ok {
					t.Errorf("comparison with nil function panicked with %T", raised)
				}
			}()
			_ = compareFunc(pair[0], pair[1])
		}()
	}
}
