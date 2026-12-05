package types

import (
	"runtime"
	"testing"
)

func TestGoLeanSubsterTypOrNilReview(t *testing.T) {
	bound := NewInterfaceType(nil, nil).Complete()
	p := NewTypeParam(NewTypeName(1, nil, "P", nil), bound)
	var typedBasic *Basic
	var typedPointer *Pointer
	subst := subster{smap: substMap{p: typedBasic}, ctxt: NewContext()}
	if got := subst.typOrNil(nil); got != Typ[Invalid] {
		t.Fatalf("nil Type returned %T instead of canonical Invalid", got)
	}
	if got := subst.typOrNil(p); got != Type(typedBasic) {
		t.Fatalf("mapped parameter returned %T instead of typed nil *Basic", got)
	}
	if got := subst.typOrNil(typedBasic); got != Type(typedBasic) {
		t.Fatalf("typed nil *Basic returned %T instead of its original interface", got)
	}
	defer func() {
		if got := recover(); got == nil {
			t.Fatal("typed nil pointer did not panic")
		} else if _, ok := got.(runtime.Error); !ok {
			t.Fatalf("typed nil pointer panic type = %T, want runtime.Error", got)
		}
	}()
	subst.typOrNil(typedPointer)
}
