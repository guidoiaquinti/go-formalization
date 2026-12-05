package types

import (
	"go/token"
	"slices"
	"testing"
)

func TestGoLeanAssertSortedMethodsReview(t *testing.T) {
	pkg := NewPackage("example.invalid/order", "order")
	sig := NewSignatureType(nil, nil, nil, nil, nil, false)
	first := NewFunc(token.NoPos, pkg, "A", sig)
	last := NewFunc(token.NoPos, pkg, "Z", sig)
	const want = "assertSortedMethods called outside debug mode"
	recoverPanic := func(call func()) (got any) {
		defer func() { got = recover() }()
		call()
		return nil
	}

	var disagreements int
	for _, list := range [][]*Func{nil, {first, last}, {last, first}, {first, first}} {
		before := slices.Clone(list)
		if got := recoverPanic(func() { assertSortedMethods(list) }); got != want {
			t.Fatalf("assertSortedMethods(%v) panic = %v, want %q", list, got, want)
		}
		if !slices.Equal(list, before) {
			t.Fatal("assertion changed the input order")
		}
		if got := recoverPanic(func() {
			if !slices.IsSortedFunc(list, compareFunc) {
				panic("methods not sorted")
			}
			panic(want)
		}); got != want {
			disagreements++
		}
	}
	if disagreements != 1 {
		t.Fatalf("checking order before the guard failed %d cases, want 1", disagreements)
	}
}
