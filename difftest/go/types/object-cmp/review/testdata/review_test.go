package types

import "testing"

func TestGoLeanReviewObjectCmp(t *testing.T) {
	makeVar := func(name string, pkg *Package) *object {
		return &NewVar(1, pkg, name, Typ[Int]).object
	}
	x := makeVar("δ", NewPackage("review/é", "p"))
	y := makeVar("δ", NewPackage("review/é", "q"))
	z := makeVar("δ", NewPackage("review/é/sub", "r"))
	hidden := makeVar("δ", nil)
	exported := makeVar("Ω", nil)
	cases := []struct {
		left, right *object
		want        int
	}{
		{hidden, exported, +1},
		{exported, hidden, -1},
		{x, y, 0},
		{x, z, -1},
		{z, x, +1},
		{hidden, hidden, 0},
	}
	for i, c := range cases {
		if got := c.left.cmp(c.right); got != c.want {
			t.Fatalf("case %d: order %d, want %d", i, got, c.want)
		}
	}
	t.Log("6 cases passed; mixed visibility and equal paths distinguish both prior mutations")
}
