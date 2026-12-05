package types

import (
	"go/token"
	"testing"
)

func TestGoLeanUnifierStringReview(t *testing.T) {
	bound := Universe.Lookup("any").Type()
	mk := func(position token.Pos, name string) *TypeParam {
		return NewTypeParam(NewTypeName(position, nil, name, nil), bound)
	}
	first, second, third, fourth := mk(90, "Z"), mk(80, "同"), mk(70, "A"), mk(60, "同")
	var shared, separate Type
	var fixed Type = NewPointer(Typ[Bool])
	u := &unifier{handles: map[*TypeParam]*Type{fourth: &separate, third: &shared, second: &fixed, first: &shared}}
	spell := func(want string) {
		t.Helper()
		for range 4 {
			if got := u.String(); got != want {
				t.Fatalf("unifier.String() = %q, want %q", got, want)
			}
			if len(u.handles) != 4 || u.handles[first] != &shared || u.handles[third] != &shared ||
				u.handles[second] != &fixed || u.handles[fourth] != &separate {
				t.Fatal("formatting changed handle bindings")
			}
		}
	}
	spell("[Z: <nil>, 同: *bool, A: <nil>, 同: <nil>]")
	shared = Typ[Int]
	spell("[Z: int, 同: *bool, A: int, 同: <nil>]")
	separate = Typ[Int]
	u.set(third, Typ[String])
	spell("[Z: string, 同: *bool, A: string, 同: int]")
	if got := new(unifier).String(); got != "[]" {
		t.Fatalf("empty unifier.String() = %q, want []", got)
	}
	t.Log("13 independent calls across ordered, shared, separate and empty handle states")
}
