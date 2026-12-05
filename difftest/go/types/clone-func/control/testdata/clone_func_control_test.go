package types

import (
	"go/token"
	"runtime"
	"testing"
)

func TestGoLeanCloneFuncControl(t *testing.T) {
	type cloner func(*Func, Type) *Func
	check := func(clone cloner) [2]bool {
		pkg := NewPackage("independent/clone", "clone")
		recv := NewVar(4, pkg, "r", NewPointer(Typ[Int]))
		sig := NewSignatureType(recv, nil, nil, nil, nil, false)
		replacement := NewSignatureType(nil, nil, nil, nil, NewTuple(NewVar(0, nil, "", Typ[String])), false)
		root := NewFunc(token.Pos(11), pkg, "hidden", sig)
		pkg.Scope().Insert(root)
		root.order_, root.scopePos_ = 7, 3
		root.hasPtrRecv_, root.nointerface = true, true

		first := clone(root, replacement)
		second := clone(first, nil)
		firstOK := first != root && first != second && first.typ == replacement &&
			first.origin == root && first.Origin() == root && first.object.parent == pkg.Scope() &&
			first.pkg == pkg && first.pos == 11 && first.name == "hidden" &&
			first.order_ == 7 && first.scopePos_ == 3 && first.hasPtrRecv_ && first.nointerface
		secondOK := second != first && second != root && second.typ == nil &&
			second.origin == root && second.Origin() == root && second.object.parent == pkg.Scope() &&
			second.pkg == pkg && second.pos == 11 && second.name == "hidden" &&
			second.order_ == 7 && second.scopePos_ == 3 && second.hasPtrRecv_ && second.nointerface
		second.name, second.origin = "changed", nil
		firstOK = firstOK && first.name == "hidden" && first.origin == root && root.name == "hidden" &&
			root.typ == sig && root.origin == nil
		return [2]bool{firstOK, secondOK}
	}
	controls := []struct {
		name  string
		clone cloner
		want  [2]bool
	}{
		{"pinned", cloneFunc, [2]bool{true, true}},
		{"origin is immediate input", func(f *Func, typ Type) *Func {
			result := cloneFunc(f, typ)
			result.origin = f
			return result
		}, [2]bool{true, false}},
		{"old type", func(f *Func, typ Type) *Func { return cloneFunc(f, f.typ) }, [2]bool{}},
		{"storage aliases input", func(f *Func, typ Type) *Func { return f }, [2]bool{}},
		{"metadata lost", func(f *Func, typ Type) *Func {
			result := cloneFunc(f, typ)
			result.nointerface = false
			return result
		}, [2]bool{}},
	}
	for _, control := range controls {
		if got := check(control.clone); got != control.want {
			t.Errorf("%s: got %v, want %v", control.name, got, control.want)
		}
	}
	func() {
		defer func() {
			if p := recover(); p == nil {
				t.Error("nil source returned")
			} else if _, ok := p.(runtime.Error); !ok {
				t.Errorf("wrong nil panic %T: %v", p, p)
			}
		}()
		cloneFunc(nil, nil)
	}()
}
