package types

import (
	"go/token"
	"math"
	"testing"
)

func TestGoLeanReviewTypeParamsByIdLess(t *testing.T) {
	bound := Universe.Lookup("any").Type()
	first := NewTypeParam(NewTypeName(token.Pos(10), nil, "Z", nil), bound)
	second := NewTypeParam(NewTypeName(token.Pos(1), nil, "A", nil), bound)
	equal := NewTypeParam(NewTypeName(token.Pos(2), nil, "B", nil), bound)
	first.id, second.id, equal.id = 1, math.MaxUint64, 1
	q := typeParamsById{second, nil, first, equal}
	for _, c := range []struct {
		i, j      int
		less      bool
		wantPanic bool
	}{
		{2, 0, true, false},
		{0, 2, false, false},
		{2, 3, false, false},
		{1, 0, false, true},
		{0, 4, false, true},
	} {
		got, panicked := func() (value, panicked bool) {
			defer func() { panicked = recover() != nil }()
			return q.Less(c.i, c.j), false
		}()
		if got != c.less || panicked != c.wantPanic {
			t.Fatalf("Less(%d,%d) = %t, panic %t; want %t, panic %t",
				c.i, c.j, got, panicked, c.less, c.wantPanic)
		}
	}
}
