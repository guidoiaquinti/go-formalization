package doc

import (
	"maps"
	"strings"
	"testing"
)

func TestGoLeanCollectFuncsReview(t *testing.T) {
	check := func(call func(*Package, []*Func)) bool {
		bindings := map[string]bool{"unchanged": false}
		pkg := &Package{syms: bindings}
		funcs := []*Func{
			{Name: "plain"},
			{Name: "M\xff", Recv: "**Type[P[Q]]"},
			nil,
			{Name: "late"},
		}
		panicked := func() (panicked bool) {
			defer func() { panicked = recover() != nil }()
			call(pkg, funcs)
			return false
		}()
		want := map[string]bool{"unchanged": false, "plain": true, "*Type.M\xff": true}
		return panicked && maps.Equal(bindings, want) && maps.Equal(pkg.syms, want)
	}
	if !check((*Package).collectFuncs) {
		t.Fatal("collectFuncs lost exact receiver spelling or writes preceding the nil function")
	}
	if check(func(pkg *Package, funcs []*Func) {
		for _, fn := range funcs {
			name := fn.Name
			if fn.Recv != "" {
				receiver := strings.TrimLeft(fn.Recv, "*")
				receiver, _, _ = strings.Cut(receiver, "[")
				name = receiver + "." + name
			}
			pkg.syms[name] = true
		}
	}) {
		t.Fatal("control accepted stripping every leading star")
	}
}
