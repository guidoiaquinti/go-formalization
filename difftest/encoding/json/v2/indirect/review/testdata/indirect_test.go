package json

import (
	"reflect"
	"testing"
)

type goLeanReviewIndirectLeaf struct{ Number int }
type goLeanReviewIndirectRoot struct{ Leaf *goLeanReviewIndirectLeaf }

func TestGoLeanIndirectIndependent(t *testing.T) {
	var root *goLeanReviewIndirectRoot
	view := addressableValue{reflect.ValueOf(&root).Elem(), true}
	retained := view.fieldByIndex(nil, true)
	if retained.Value != view.Value || !retained.forcedAddr || !retained.IsNil() || root != nil {
		t.Fatal("empty field path changed the nil root pointer")
	}
	if blocked := view.indirect(false); blocked.IsValid() || blocked.forcedAddr || root != nil {
		t.Fatal("allocation-disabled nil pointer did not produce invalid view")
	}
	immutable := addressableValue{reflect.ValueOf(root), true}
	if blocked := immutable.indirect(true); blocked.IsValid() || blocked.forcedAddr || root != nil {
		t.Fatal("nonsettable nil pointer produced a value")
	}
	got := view.indirect(true)
	if root == nil || !got.CanAddr() || !got.CanSet() || got.forcedAddr ||
		got.Addr().Interface() != root || root.Leaf != nil {
		t.Fatal("root allocation failed to return the original struct")
	}
	last := view.fieldByIndex([]int{0}, true)
	if !last.IsNil() || last.forcedAddr || !last.CanSet() || root.Leaf != nil {
		t.Fatal("terminal pointer should be returned without dereference")
	}
	field := view.fieldByIndex([]int{0, 0}, true)
	if root.Leaf == nil || field.Int() != 0 || !field.CanSet() || field.forcedAddr {
		t.Fatal("traversal failed to allocate and descend to zeroed leaf")
	}
	field.SetInt(39)
	if root.Leaf.Number != 39 {
		t.Fatal("setting the returned field did not update the leaf")
	}
	copyRoot := addressableValue{reflect.ValueOf(*root), true}
	ptr := copyRoot.fieldByIndex([]int{0}, false)
	if ptr.CanSet() || ptr.CanAddr() || !ptr.forcedAddr || ptr.Interface() != root.Leaf {
		t.Fatal("field selection changed forcing or pointer on an unaddressable struct")
	}
	through := copyRoot.fieldByIndex([]int{0, 0}, false)
	if !through.CanSet() || through.forcedAddr || through.Int() != 39 {
		t.Fatal("dereferencing an existing pointer failed to recover addressability")
	}
	through.SetInt(73)
	if root.Leaf.Number != 73 {
		t.Fatal("existing pointer traversal returned detached storage")
	}
	bad := addressableValue{reflect.Value{}, true}
	if got := bad.fieldByIndex([]int{0}, true); got.IsValid() || !got.forcedAddr {
		t.Fatal("invalid non-pointer view did not return itself")
	}
}
