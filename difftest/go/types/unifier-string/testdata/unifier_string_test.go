package types

import (
	"fmt"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanUnifierString(t *testing.T) {
	names := []string{"Z", "A", "型", "A"}
	params := make([]*TypeParam, len(names))
	bound := Universe.Lookup("any").Type()
	for i, name := range names {
		// Reverse source positions to ensure formatting follows creation ID.
		params[i] = NewTypeParam(NewTypeName(token.Pos(len(names)-i), nil, name, nil), bound)
	}
	pkg := NewPackage("example.org/dep", "short")
	named := NewNamed(NewTypeName(token.NoPos, pkg, "値", nil), Typ[Int], nil)
	leaves := []Type{nil, Typ[Int], Typ[String], NewSlice(Typ[Bool]), named, params[1]}
	var rows strings.Builder
	record := func(order, choices []int, u *unifier) {
		rows.WriteByte('0')
		for i, id := range order {
			fmt.Fprintf(&rows, " %d %d", id, choices[i])
		}
		got := u.String()
		fields := make([]string, len(got))
		for i := range len(got) {
			fields[i] = strconv.Itoa(int(got[i]))
		}
		fmt.Fprintf(&rows, "|%s\n", strings.Join(fields, ","))
	}
	var visit func(order []int, used uint)
	visit = func(order []int, used uint) {
		keys := make([]*TypeParam, len(order))
		for i, id := range order {
			keys[i] = params[id]
		}
		choices := make([]int, len(order))
		args := make([]Type, len(order))
		var choose func(int)
		choose = func(i int) {
			if i == len(order) {
				record(order, choices, newUnifier(nil, keys, args, false))
				return
			}
			for j, ty := range leaves {
				choices[i], args[i] = j, ty
				choose(i + 1)
			}
		}
		choose(0)
		for next := range params {
			if used&(1<<next) == 0 {
				visit(append(order, next), used|(1<<next))
			}
		}
	}
	visit(nil, 0)
	record(nil, nil, new(unifier))

	// A shared handle initially has no type, then both keys resolve to the
	// same type after assigning through one handle.
	order := []int{2, 0, 1}
	u := newUnifier(nil, []*TypeParam{params[2], params[0], params[1]}, []Type{nil, nil, leaves[3]}, false)
	u.handles[params[0]] = u.handles[params[2]]
	record(order, []int{0, 0, 3}, u)
	u.set(params[0], named)
	record(order, []int{4, 4, 3}, u)
	if err := os.WriteFile(os.Getenv("GOLEAN_UNIFIER_STRING_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
