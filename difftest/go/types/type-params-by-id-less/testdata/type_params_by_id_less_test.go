package types

import (
	"fmt"
	"go/token"
	"math"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTypeParamsByIdLess(t *testing.T) {
	bound := Universe.Lookup("any").Type()
	names := []string{"Z", "A", "A", "型", "_", "T"}
	var genuine []*TypeParam
	for i, name := range names {
		genuine = append(genuine, NewTypeParam(NewTypeName(token.Pos(len(names)-i), nil, name, nil), bound))
		if i > 0 && genuine[i-1].id >= genuine[i].id {
			t.Fatal("fixture parameter IDs do not follow creation order")
		}
	}
	queue := typeParamsById{genuine[4], genuine[1], genuine[0], nil, genuine[5], genuine[3], genuine[2]}
	for _, id := range []uint64{0, 1, 1 << 63, math.MaxUint64 - 1, math.MaxUint64, math.MaxUint64} {
		p := NewTypeParam(NewTypeName(token.Pos(1), nil, "B", nil), bound)
		p.id = id
		queue = append(queue, p)
	}
	var rows strings.Builder
	record := func(s typeParamsById, i, j int) {
		t.Helper()
		id := func(k int) {
			if k < 0 || k >= len(s) || s[k] == nil {
				fmt.Fprint(&rows, "-1")
				return
			}
			fmt.Fprint(&rows, s[k].id)
		}
		id(i)
		rows.WriteByte(' ')
		id(j)
		got, panicked := func() (got, panicked bool) {
			defer func() { panicked = recover() != nil }()
			return s.Less(i, j), false
		}()
		if panicked {
			fmt.Fprintln(&rows, "|panic")
		} else {
			fmt.Fprintf(&rows, "|%t\n", got)
		}
	}
	for _, s := range []typeParamsById{nil, queue} {
		for i := -1; i <= len(s)+1; i++ {
			for j := -1; j <= len(s)+1; j++ {
				record(s, i, j)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_TYPE_PARAMS_BY_ID_LESS_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
