package doc

import (
	"maps"
	"testing"
)

func TestGoLeanCollectValuesReview(t *testing.T) {
	check := func(call func(*Package, []*Value)) bool {
		symbols := map[string]bool{"\xff": false, "unchanged": false}
		pkg := &Package{syms: symbols}
		values := []*Value{{Names: []string{"", "_", "\xff", "\xff"}}, nil, {Names: []string{"late"}}}
		panicked := func() (panicked bool) {
			defer func() { panicked = recover() != nil }()
			call(pkg, values)
			return false
		}()
		want := map[string]bool{"": true, "_": true, "\xff": true, "unchanged": false}
		return panicked && maps.Equal(symbols, want) && maps.Equal(pkg.syms, want)
	}
	if !check((*Package).collectValues) {
		t.Fatal("collection lost exact keys or writes before the nil value")
	}
	if check(func(pkg *Package, values []*Value) {
		for _, value := range values {
			if value == nil {
				continue
			}
			for _, name := range value.Names {
				pkg.syms[name] = true
			}
		}
	}) {
		t.Fatal("control accepted skipping the nil value and writing later names")
	}
}
