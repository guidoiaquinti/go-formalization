package types

import (
	"go/token"
	"math"
	"testing"
)

func TestGoLeanCmpPosReview(t *testing.T) {
	files := token.NewFileSet()
	first := files.AddFile("z.go", -1, 8)
	second := files.AddFile("a.go", -1, 8)
	cases := []struct {
		p, q token.Pos
		want int
	}{
		{3, 1, 2},
		{1, 3, -2},
		{3, 3, 0},
		{math.MaxInt, -1, math.MinInt},
		{math.MinInt, 1, math.MaxInt},
		{second.Pos(1), first.Pos(1), 9},
	}
	var signOnlyFailures int
	for _, c := range cases {
		if got := cmpPos(c.p, c.q); got != c.want {
			t.Fatalf("cmpPos(%d, %d) = %d, want %d", c.p, c.q, got, c.want)
		}
		signOnly := 0
		if c.p < c.q {
			signOnly = -1
		} else if c.p > c.q {
			signOnly = 1
		}
		if signOnly != c.want {
			signOnlyFailures++
		}
	}
	if signOnlyFailures != 5 {
		t.Fatalf("sign-only comparison disagreed on %d cases, want 5", signOnlyFailures)
	}
	t.Log("Six cases passed; sign-only comparison disagreed on five.")
}
