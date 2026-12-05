package types

import (
	"fmt"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypeParamsByIdSwap(t *testing.T) {
	bound := Universe.Lookup("any").Type()
	a := NewTypeParam(NewTypeName(token.Pos(2), nil, "T", nil), bound)
	b := NewTypeParam(NewTypeName(token.Pos(1), nil, "T", nil), bound)
	idA, idB := a.id, b.id
	pool := []*TypeParam{nil, a, b}
	identity := func(p *TypeParam) int {
		for k, want := range pool {
			if p == want {
				return k - 1
			}
		}
		t.Fatal("Swap produced unexpected pointer")
		return -2
	}
	var rows strings.Builder
	record := func(ids []int, i, j int) {
		t.Helper()
		var s typeParamsById
		if ids != nil {
			backing := make(typeParamsById, len(ids)+2)
			backing[0], backing[len(backing)-1] = a, b
			s = backing[1 : len(backing)-1]
			defer func() {
				if backing[0] != a || backing[len(backing)-1] != b {
					t.Fatal("Swap modified a slot outside its slice")
				}
			}()
			for k, id := range ids {
				s[k] = pool[id]
			}
		}
		fmt.Fprintf(&rows, "%d %d", i, j)
		for _, ptr := range s {
			fmt.Fprintf(&rows, " %d", identity(ptr))
		}
		panicked := func() (panicked bool) {
			defer func() { panicked = recover() != nil }()
			s.Swap(i, j)
			return false
		}()
		if a.id != idA || b.id != idB || a.Obj().Pos() != 2 || b.Obj().Pos() != 1 {
			t.Fatal("Swap mutated a type parameter")
		}
		status := "ok"
		if panicked {
			status = "panic"
		}
		state := make([]string, len(s))
		for k, ptr := range s {
			state[k] = strconv.Itoa(identity(ptr))
		}
		fmt.Fprintf(&rows, "|%s:%s\n", status, strings.Join(state, ","))
	}
	allPairs := func(ids []int) {
		for i := -1; i <= len(ids)+1; i++ {
			for j := -1; j <= len(ids)+1; j++ {
				record(ids, i, j)
			}
		}
	}
	allPairs(nil)
	for size := range 5 {
		ids := make([]int, size)
		var visit func(int)
		visit = func(k int) {
			if k == size {
				allPairs(ids)
				return
			}
			for id := range pool {
				ids[k] = id
				visit(k + 1)
			}
		}
		visit(0)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_TYPE_PARAMS_BY_ID_SWAP_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
