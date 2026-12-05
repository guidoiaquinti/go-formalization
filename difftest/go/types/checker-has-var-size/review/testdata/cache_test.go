package types

import (
	"go/token"
	"testing"
)

func TestGoLeanHasVarSizeReview(t *testing.T) {
	fset := token.NewFileSet()
	pkg := NewPackage("review.invalid/varsize", "test")
	simd := NewPackage("simd", "differentName")
	check := NewChecker(&Config{}, fset, pkg, nil)
	parameter := NewTypeParam(NewTypeName(token.NoPos, pkg, "T", nil), Universe.Lookup("any").Type())
	named := func(owner *Package, name string, rhs Type) *Named {
		return check.newNamed(NewTypeName(token.NoPos, owner, name, nil), rhs, nil)
	}
	fields := func(left, right Type) *Struct {
		return NewStruct([]*Var{
			NewField(token.NoPos, pkg, "First", left, false),
			NewField(token.NoPos, pkg, "Second", right, false),
		}, nil)
	}
	cache := func(n *Named) byte {
		if !n.stateHas(hasVarSize) {
			return '-'
		}
		if n.varSize {
			return '1'
		}
		return '0'
	}
	verify := func(root, lhs, rhs *Named, want bool, states string) {
		t.Helper()
		for range 2 {
			result := check.hasVarSize(root)
			got := string([]byte{cache(root), cache(lhs), cache(rhs)})
			if result != want || got != states || len(check.objPath) != 0 || len(check.objPathIdx) != 0 {
				t.Fatalf("%s: variable=%t caches=%s active path=%d, want variable=%t caches=%s and balanced path",
					root.Obj().Name(), result, got, len(check.objPath), want, states)
			}
		}
	}
	left := named(pkg, "Variable", parameter)
	right := named(pkg, "Unvisited", Typ[Int])
	verify(named(pkg, "Root", fields(left, right)), left, right, true, "11-")

	left = named(pkg, "FixedFirst", Typ[Int])
	right = named(pkg, "FixedSecond", NewPointer(parameter))
	verify(named(simd, "_simd", fields(left, right)), left, right, true, "100")

	left = named(pkg, "SimdVariable", parameter)
	right = named(pkg, "SimdUnvisited", parameter)
	verify(named(simd, "_simd", fields(left, right)), left, right, true, "11-")

	left = named(pkg, "HiddenBySlice", parameter)
	right = named(pkg, "HiddenByPointer", parameter)
	verify(named(pkg, "FixedThroughReferences", fields(NewSlice(left), NewPointer(right))), left, right, false, "0--")

	for _, c := range []struct {
		owner *Package
		name  string
	}{
		{simd, "Other"}, {pkg, "_simd"}, {nil, "_simd"},
	} {
		left = named(pkg, "FixedFirst", Typ[Int])
		right = named(pkg, "FixedSecond", Typ[Int])
		verify(named(c.owner, c.name, fields(left, right)), left, right, false, "000")
	}
	// Seed a projected cache hit with still-cold children. A genuine
	// cold walk would visit these children and return false.
	left = named(pkg, "CacheHitLeft", Typ[Int])
	right = named(pkg, "CacheHitRight", Typ[Int])
	warmRoot := named(pkg, "Cached", fields(left, right))
	warmRoot.varSize = true
	warmRoot.setState(hasVarSize)
	verify(warmRoot, left, right, true, "1--")
	t.Log("16 independent short-circuit, cache and SIMD path/name queries passed")
}
