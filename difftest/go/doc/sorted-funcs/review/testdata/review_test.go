package doc

import (
	"go/ast"
	"slices"
	"testing"
)

func TestGoLeanSortedFuncsReview(t *testing.T) {
	decl := &ast.FuncDecl{}
	direct := &Func{Name: "A", Orig: "*É", Decl: decl}
	hidden := &Func{Name: "B", Orig: "*É", Level: 1, Decl: decl}
	private := &Func{Name: "C\xff", Orig: "*é", Level: 1, Decl: decl}
	conflict := &Func{Name: "D"}
	methods := methodSet{direct.Name: direct, hidden.Name: hidden, private.Name: private, conflict.Name: conflict}
	for _, test := range []struct {
		all  bool
		want []*Func
	}{
		{false, []*Func{direct, private}},
		{true, []*Func{direct, hidden, private}},
	} {
		got := sortedFuncs(methods, test.all)
		if !slices.Equal(got, test.want) || cap(got) != len(methods) {
			t.Fatalf("allMethods=%t: got %v, capacity %d, want %v", test.all, got, cap(got), test.want)
		}
		got[0] = nil
		if !slices.Equal(sortedFuncs(methods, test.all), test.want) {
			t.Fatal("returned list changed a later result")
		}
	}
	if empty := sortedFuncs(nil, true); empty == nil || len(empty) != 0 {
		t.Fatalf("nil method set returned %#v", empty)
	}
}
