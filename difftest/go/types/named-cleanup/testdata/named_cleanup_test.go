package types

import (
	"fmt"
	"go/token"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func TestGoLeanNamedCleanup(t *testing.T) {
	fset := token.NewFileSet()
	pkg := NewPackage("example.org/fixture", "fixture")
	check := NewChecker(&Config{}, fset, pkg, nil)
	terminal := []Type{Typ[Int], Typ[String], Typ[Bool], NewSlice(Typ[Int]), NewArray(Typ[Bool], 3)}
	var rows strings.Builder
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}

	for typeID, base := range terminal {
		for _, owner := range []*Checker{nil, check} {
			for mode := range 7 {
				loaded := -1
				var n, prior *Named
				want, rhs := base, typeID
				obj := NewTypeName(token.NoPos, pkg, "N", nil)
				switch mode {
				case 0:
					n = owner.newNamed(obj, base, nil)
				case 1:
					n = owner.newNamed(obj, base, nil)
					n.Underlying()
				case 2:
					n = owner.newNamed(obj, nil, nil)
					n.allowNilRHS = true
					want, rhs = nil, -1
				case 3:
					prior = owner.newNamed(NewTypeName(token.NoPos, pkg, "P", nil), base, nil)
					n = owner.newNamed(obj, prior, nil)
				case 4:
					n = owner.newNamed(obj, nil, nil)
					n.loader = func(current *Named) ([]*TypeParam, Type, []*Func, []func()) {
						if current != n || loaded != -1 {
							t.Fatal("unexpected lazy loader call")
						}
						loaded = bit(current.check != nil)
						return nil, base, nil, nil
					}
				case 5, 6:
					param := NewTypeParam(NewTypeName(token.NoPos, pkg, "T", nil), Universe.Lookup("any").Type())
					origin := NewNamed(NewTypeName(token.NoPos, pkg, "G", nil), NewSlice(param), nil)
					origin.SetTypeParams([]*TypeParam{param})
					n = owner.newNamedInstance(token.NoPos, origin, []Type{base}, nil)
					want = NewSlice(base)
					if mode == 6 {
						n.Underlying()
					}
				}
				underlyingID := func() int {
					if n.underlying == nil {
						return -1
					}
					if want == nil || !Identical(n.underlying, want) {
						t.Fatalf("mode %d: unexpected underlying type %v", mode, n.underlying)
					}
					return typeID
				}
				originalObj, originalInst := n.obj, n.inst
				fmt.Fprintf(&rows, "%d %d %d %d %d %d|", bit(n.check != nil), bit(n.inst != nil),
					underlyingID(), atomic.LoadUint32(&n.state_), bit(n.loader != nil), rhs)
				for repeat := range 2 {
					if repeat != 0 {
						rows.WriteByte(';')
					}
					loaded = -1
					n.cleanup()
					if n.obj != originalObj || n.inst != originalInst {
						t.Fatal("cleanup changed declaration or instance identity")
					}
					if prior != nil && prior.underlying != base {
						t.Fatal("cleanup failed to resolve the ordinary dependency chain")
					}
					fmt.Fprintf(&rows, "%t %d %d %d", n.check != nil, atomic.LoadUint32(&n.state_), underlyingID(), loaded)
				}
				fmt.Fprintln(&rows)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_NAMED_CLEANUP_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
