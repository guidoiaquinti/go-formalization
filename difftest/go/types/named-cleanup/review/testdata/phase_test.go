package types

import (
	"go/token"
	"sync/atomic"
	"testing"
)

func TestGoLeanReviewNamedCleanup(t *testing.T) {
	pkg := NewPackage("review", "review")
	check := NewChecker(&Config{}, token.NewFileSet(), pkg, nil)
	ordinary := check.newNamed(NewTypeName(token.NoPos, pkg, "Lazy", nil), nil, nil)
	calls, delayed := 0, 0
	ordinary.loader = func(current *Named) ([]*TypeParam, Type, []*Func, []func()) {
		calls++
		if current != ordinary || current.check != check {
			t.Fatal("loader lost the original checker")
		}
		return nil, Typ[Bool], nil, []func(){func() {
			delayed++
			if current.check != check || !current.stateHas(hasUnder) || current.underlying != Typ[Bool] {
				t.Fatal("delayed callback did not see the published underlying type and original checker")
			}
		}}
	}
	for range 2 {
		ordinary.cleanup()
		if ordinary.check != nil || ordinary.loader != nil ||
			ordinary.underlying != Typ[Bool] || calls != 1 || delayed != 1 {
			t.Fatal("cleanup failed to detach or repeated an initialization callback")
		}
	}
	param := NewTypeParam(NewTypeName(token.NoPos, pkg, "P", nil), Universe.Lookup("any").Type())
	origin := NewNamed(NewTypeName(token.NoPos, pkg, "Box", nil), NewSlice(param), nil)
	origin.SetTypeParams([]*TypeParam{param})
	instance := check.newNamedInstance(token.NoPos, origin, []Type{Typ[Uint16]}, nil)
	flags := atomic.LoadUint32(&instance.state_)
	instance.cleanup()
	if instance.check != nil || instance.underlying != nil || atomic.LoadUint32(&instance.state_) != flags {
		t.Fatal("cleanup eagerly expanded an instance")
	}
	cached := check.newNamed(NewTypeName(token.NoPos, pkg, "Cached", nil), Typ[Int], nil)
	before := cached.Underlying()
	flags = atomic.LoadUint32(&cached.state_)
	cached.cleanup()
	if cached.check != nil || cached.underlying != before || atomic.LoadUint32(&cached.state_) != flags {
		t.Fatal("cleanup modified an already resolved ordinary type")
	}
}
