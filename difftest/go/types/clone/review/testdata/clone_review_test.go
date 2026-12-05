package types

import (
	"runtime"
	"testing"
)

func TestGoLeanCloneReview(t *testing.T) {
	type payload struct {
		value  int
		cell   *int
		items  []int
		lookup map[string]int
	}
	initial := 13
	source := payload{13, &initial, []int{5}, map[string]int{"x": 77}}
	copy := clone(&source)
	if copy == nil || copy == &source {
		t.Fatal("expected a separate nonnil outer copy")
	}
	if copy.value != 13 || copy.cell != source.cell || len(copy.items) != 1 || copy.items[0] != 5 || copy.lookup["x"] != 77 {
		t.Fatalf("copied fields differ: %+v", copy)
	}
	*copy.cell = 19
	copy.items[0] = 23
	copy.lookup["x"] = 29
	if *source.cell != 19 || source.items[0] != 23 || source.lookup["x"] != 29 {
		t.Fatal("the pointer, slice or map target was not shared")
	}
	copy.value, copy.cell, copy.items, copy.lookup = 31, nil, nil, nil
	if source.value != 13 || source.cell != &initial || len(source.items) != 1 || source.lookup["x"] != 29 {
		t.Fatal("replacing fields in the clone changed the outer source")
	}
	if got := clone(new([0]int)); got == nil {
		t.Fatal("cloning a nonnil zero-sized value returned nil")
	}
	defer func() {
		if got := recover(); got == nil {
			t.Error("cloning a nil pointer returned normally")
		} else if _, ok := got.(runtime.Error); !ok {
			t.Errorf("nil clone panic type = %T, want runtime.Error", got)
		}
	}()
	_ = clone((*payload)(nil))
}
