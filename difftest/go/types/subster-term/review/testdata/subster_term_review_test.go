package types

import (
	"runtime"
	"testing"
)

func TestGoLeanSubsterTermReview(t *testing.T) {
	bound := NewInterfaceType(nil, nil).Complete()
	p := NewTypeParam(NewTypeName(1, nil, "P", nil), bound)
	q := NewTypeParam(NewTypeName(2, nil, "Q", nil), bound)
	keeps := subster{smap: substMap{p: p}, ctxt: NewContext()}
	changes := subster{smap: substMap{p: q, q: Typ[String]}, ctxt: NewContext()}
	for _, tilde := range []bool{false, true} {
		source := NewTerm(tilde, p)
		if got := keeps.term(source); got != source || got.Tilde() != tilde || got.Type() != p {
			t.Errorf("identity substitution lost the original term for tilde=%t", tilde)
		}
		got := changes.term(source)
		if got == nil || got == source || got.Tilde() != tilde || got.Type() != q || source.Type() != p {
			t.Errorf("changed substitution lost storage, tilde or type identity for tilde=%t", tilde)
		}
	}
	func() {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Error("nil term did not produce runtime.Error")
			}
		}()
		_ = changes.term(nil)
	}()
	func() {
		defer func() {
			if got := recover(); got != "nil typ" {
				t.Errorf("nil input type panic = %v, want nil typ", got)
			}
		}()
		_ = changes.term(NewTerm(true, nil))
	}()
}
