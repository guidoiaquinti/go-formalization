package doc

import (
	"go/ast"
	"slices"
	"testing"
)

func TestGoLeanRememberReview(t *testing.T) {
	r := new(reader)
	first, spare := &ast.InterfaceType{Interface: 1}, &ast.InterfaceType{Interface: 2}
	key := "raw\x00\xff"
	r.remember(key, nil)
	if r.fixmap == nil || !slices.Equal(r.fixmap[key], []*ast.InterfaceType{nil}) {
		t.Fatalf("nil map initialization = %v", r.fixmap)
	}

	backing := []*ast.InterfaceType{first, spare}
	alias := r.fixmap
	alias[key] = backing[:1]
	alias["other"] = []*ast.InterfaceType{spare}
	r.remember(key, first)
	if got := alias[key]; !slices.Equal(got, []*ast.InterfaceType{first, first}) ||
		&got[0] != &backing[0] || backing[1] != first || !slices.Equal(alias["other"], []*ast.InterfaceType{spare}) {
		t.Fatalf("unexpected map or backing update: %v, %v", alias, backing)
	}
}
