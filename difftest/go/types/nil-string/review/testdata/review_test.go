package types

import (
	"runtime"
	"testing"
)

func TestGoLeanReviewNilString(t *testing.T) {
	pkg := NewPackage("review/objects", "objects")
	detached := &Nil{object{name: "alias", typ: Typ[String], pkg: pkg}}
	pkg.Scope().Insert(detached)
	objects := []*Nil{Universe.Lookup("nil").(*Nil), detached, {}}
	nameMismatches := 0
	for i, obj := range objects {
		if got := obj.String(); got != "nil" {
			t.Errorf("receiver %d: got %q, want nil", i, got)
		}
		if obj.Name() != "nil" {
			nameMismatches++
		}
	}
	if nameMismatches != 2 {
		t.Errorf("name-dependent mutant disagreed on %d receivers, want 2", nameMismatches)
	}
	defer func() {
		if raised := recover(); raised == nil {
			t.Error("typed nil receiver returned normally")
		} else if _, ok := raised.(runtime.Error); !ok {
			t.Errorf("typed nil receiver panicked with %T, want runtime.Error", raised)
		}
	}()
	_ = (*Nil)(nil).String()
}
