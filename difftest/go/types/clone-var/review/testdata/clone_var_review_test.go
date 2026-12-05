package types

import (
	"go/token"
	"runtime"
	"testing"
)

func TestGoLeanCloneVarReview(t *testing.T) {
	pkg := NewPackage("probe/var-review", "probe")
	root := NewField(token.Pos(13), pkg, "Item", Typ[Int], true)
	before := *root
	first := cloneVar(root, nil)
	want := before
	want.typ, want.origin = nil, root
	if first == nil || first == root || *first != want || *root != before {
		t.Fatal("first clone lost source metadata, nil replacement, or original identity")
	}
	second := cloneVar(first, Typ[Bool])
	want.typ = Typ[Bool]
	if second == nil || second == first || second == root || *second != want || *root != before || first.Type() != nil {
		t.Fatal("second clone failed to retain the declaration origin or separate storage")
	}
	second.pos = token.Pos(29)
	second.name = "Changed"
	if first.Pos() != 13 || first.Name() != "Item" || *root != before {
		t.Fatal("writing the second clone changed an earlier descriptor")
	}
	defer func() {
		if got := recover(); got == nil {
			t.Error("cloneVar(nil, type) returned normally")
		} else if _, ok := got.(runtime.Error); !ok {
			t.Errorf("nil cloneVar panic type = %T, want runtime.Error", got)
		}
	}()
	_ = cloneVar(nil, Typ[Bool])
}
