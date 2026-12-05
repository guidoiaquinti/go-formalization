package types

import (
	"go/token"
	"slices"
	"testing"
)

func TestGoLeanReviewTypeParamsByIdSwap(t *testing.T) {
	bound := Universe.Lookup("any").Type()
	a := NewTypeParam(NewTypeName(token.NoPos, nil, "A", nil), bound)
	b := NewTypeParam(NewTypeName(token.NoPos, nil, "B", nil), bound)
	for _, c := range []struct {
		i, j      int
		want      typeParamsById
		wantPanic bool
	}{
		{0, 2, typeParamsById{b, nil, a}, false},
		{1, 1, typeParamsById{a, nil, b}, false},
		{1, 2, typeParamsById{a, b, nil}, false},
		{0, 3, typeParamsById{a, nil, b}, true},
		{-1, 2, typeParamsById{a, nil, b}, true},
	} {
		backing := typeParamsById{b, a, nil, b, a}
		view := backing[1:4]
		panicked := func() (got bool) {
			defer func() { got = recover() != nil }()
			view.Swap(c.i, c.j)
			return false
		}()
		if panicked != c.wantPanic || !slices.Equal(backing[1:4], c.want) ||
			backing[0] != b || backing[4] != a || a.Obj().Name() != "A" || b.Obj().Name() != "B" {
			t.Fatalf("Swap(%d,%d) yielded panic=%t and unexpected state=%t",
				c.i, c.j, panicked, !slices.Equal(backing[1:4], c.want))
		}
	}
}
