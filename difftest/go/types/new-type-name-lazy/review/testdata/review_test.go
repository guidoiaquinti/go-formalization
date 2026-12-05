package types

import "testing"

func TestGoLeanReviewNewTypeNameLazy(t *testing.T) {
	pkg := NewPackage("review/lazy", "lazy")
	var calls [2]int
	var seen [2]*Named
	builder := func(i int, rhs Type) func(*Named) ([]*TypeParam, Type, []*Func, []func()) {
		return func(n *Named) ([]*TypeParam, Type, []*Func, []func()) {
			calls[i]++
			seen[i] = n
			return nil, rhs, nil, nil
		}
	}
	a := _NewTypeNameLazy(42, pkg, "Same", builder(0, Typ[Int]))
	b := _NewTypeNameLazy(42, pkg, "Same", builder(1, Typ[String]))
	an, bn := a.Type().(*Named), b.Type().(*Named)
	if calls != [2]int{} || a == b || an == bn {
		t.Fatalf("constructor called a loader early or reused a descriptor: calls=%v", calls)
	}
	for i, obj := range []*TypeName{a, b} {
		n := []*Named{an, bn}[i]
		if obj.Pos() != 42 || obj.Pkg() != pkg || obj.Name() != "Same" || n.Obj() != obj ||
			n.loader == nil || n.fromRHS != nil || len(n.methods) != 0 || n.state_ != 0 {
			t.Fatalf("construction %d left incorrect metadata", i)
		}
	}
	if got := bn.Underlying(); got != Typ[String] || calls != [2]int{0, 1} || seen[1] != bn {
		t.Fatalf("forcing second descriptor loaded %v with calls %v", got, calls)
	}
	if got := an.Underlying(); got != Typ[Int] || calls != [2]int{1, 1} || seen[0] != an {
		t.Fatalf("forcing first descriptor loaded %v with calls %v", got, calls)
	}
	t.Log("2 constructions passed; eager callback or dropped loader disagrees on both")
}
