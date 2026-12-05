package types

import (
	"go/constant"
	"go/token"
	"math"
	"testing"
)

func TestGoLeanNodeQueuePriorityReview(t *testing.T) {
	mk := func(kind, deps int, order uint32, name string) *graphNode {
		var obj dependency
		switch kind {
		case 0:
			obj = NewConst(token.NoPos, nil, name, Typ[Int], constant.MakeInt64(1))
		case 1:
			obj = NewVar(token.NoPos, nil, name, Typ[Int])
		default:
			obj = NewFunc(token.NoPos, nil, name, NewSignatureType(nil, nil, nil, nil, nil, false))
		}
		obj.setOrder(order)
		return &graphNode{obj: obj, ndeps: deps}
	}
	cases := []struct {
		name      string
		lhs, rhs  *graphNode
		wantLess  bool
		wantAfter bool
	}{
		{"constant priority", mk(0, math.MaxInt, math.MaxUint32, "Z"), mk(1, 0, 1, "A"), true, false},
		{"forward dependency priority", mk(0, 3, math.MaxUint32, "Z"), mk(0, 4, 1, "A"), true, false},
		{"reverse dependency priority", mk(1, math.MaxInt, 1, "A"), mk(2, 0, math.MaxUint32, "Z"), false, true},
		{"unsigned order final key", mk(2, 3, 1, "Z"), mk(1, 3, 1<<31, "A"), true, false},
		{"equal keys different nonconstant kinds", mk(1, 3, 7, "Z"), mk(2, 3, 7, "A"), false, false},
		{"equal keys distinct constants", mk(0, 9, 3, "Z"), mk(0, 9, 3, "A"), false, false},
	}
	for _, c := range cases {
		q := nodeQueue{c.rhs, c.lhs}
		if got, reverse := q.Less(1, 0), q.Less(0, 1); got != c.wantLess || reverse != c.wantAfter {
			t.Errorf("%s: got (%t, %t), want (%t, %t)", c.name, got, reverse, c.wantLess, c.wantAfter)
		}
		if q.Less(0, 0) || q.Less(1, 1) {
			t.Errorf("%s: a node sorted before itself", c.name)
		}
	}
	t.Logf("%d independent ordered node comparisons passed", len(cases)*4)
}
