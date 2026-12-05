package types

import (
	"go/token"
	"testing"
)

func TestGoLeanReviewTypeParamsByIdLen(t *testing.T) {
	bound := Universe.Lookup("any").Type()
	param := NewTypeParam(NewTypeName(token.NoPos, nil, "P", nil), bound)
	backing := typeParamsById{param, nil, param, param, nil}
	for _, c := range []struct {
		queue typeParamsById
		want  int
	}{
		{nil, 0},
		{backing[1:1:5], 0},
		{backing[1:4:4], 3},
		{backing[1:4:5], 3},
		{backing[4:5:5], 1},
	} {
		if got := c.queue.Len(); got != c.want {
			t.Fatalf("capacity %d: Len = %d, want %d", cap(c.queue), got, c.want)
		}
	}
}
