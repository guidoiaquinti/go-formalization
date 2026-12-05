package types

import (
	"fmt"
	"go/token"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTypeParamsByIdLen(t *testing.T) {
	bound := Universe.Lookup("any").Type()
	a := NewTypeParam(NewTypeName(token.Pos(2), nil, "T", nil), bound)
	b := NewTypeParam(NewTypeName(token.Pos(1), nil, "T", nil), bound)
	var rows strings.Builder
	record := func(s typeParamsById) {
		t.Helper()
		fmt.Fprint(&rows, cap(s))
		for _, ptr := range s {
			switch ptr {
			case nil:
				fmt.Fprint(&rows, " -1")
			case a:
				fmt.Fprint(&rows, " 0")
			case b:
				fmt.Fprint(&rows, " 1")
			default:
				t.Fatal("unexpected type parameter")
			}
		}
		fmt.Fprintf(&rows, "|%d\n", s.Len())
	}

	record(nil)
	for capacity := range 65 {
		for pattern := range 3 {
			s := make(typeParamsById, capacity)
			for i := range s {
				switch pattern {
				case 1:
					s[i] = a
				case 2:
					s[i] = []*TypeParam{b, nil, a}[i%3]
				}
			}
			for live := range capacity + 1 {
				record(s[:live])
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_TYPE_PARAMS_BY_ID_LEN_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
