package types

import (
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypeLists(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TYPE_LISTS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)

	var types [9]Type
	var params [9]*TypeParam
	for i := range types {
		types[i] = NewPointer(Typ[Int])
		params[i] = NewTypeParam(NewTypeName(token.NoPos, nil, fmt.Sprintf("T%d", i), nil), Universe.Lookup("any").Type())
	}
	types[0], params[0] = nil, nil
	typeIDs := map[Type]int{}
	paramIDs := map[*TypeParam]int{}
	for i := range types {
		typeIDs[types[i]], paramIDs[params[i]] = i, i
	}

	for i := 0; ; i++ {
		var row struct {
			Mode, Index, Stop int
			IDs               []int
			Want              string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows", i)
				return
			}
			t.Fatal(err)
		}
		var list *TypeList
		var paramList *TypeParamList
		switch row.Mode {
		case 1:
			list = &TypeList{}
			paramList = &TypeParamList{}
		case 2:
			items := make([]Type, len(row.IDs))
			pitems := make([]*TypeParam, len(row.IDs))
			for j, id := range row.IDs {
				items[j], pitems[j] = types[id], params[id]
			}
			list = &TypeList{items}
			paramList = &TypeParamList{pitems}
		}
		ts, ps := list.list(), paramList.list()
		var seen, seenParams []int
		for value := range list.Types() {
			seen = append(seen, typeIDs[value])
			if len(seen) > row.Stop {
				break
			}
		}
		for value := range paramList.TypeParams() {
			seenParams = append(seenParams, paramIDs[value])
			if len(seenParams) > row.Stop {
				break
			}
		}
		fresh := newTypeList(ts)
		constructor := "nil"
		if fresh != nil {
			constructor = "copied"
			if len(ts) > 0 && &fresh.list()[0] == &ts[0] {
				constructor = "shared"
			}
		}
		got := fmt.Sprintf("%s|%d|%s|%s|%s|%d|%s|%s|%s",
			listIdentitySlice(ts, typeIDs), list.Len(), listAt(func() int { return typeIDs[list.At(row.Index)] }), listIdentities(seen),
			listIdentitySlice(ps, paramIDs), paramList.Len(), listAt(func() int { return paramIDs[paramList.At(row.Index)] }), listIdentities(seenParams), constructor)
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
}

func listIdentities(ids []int) string {
	items := make([]string, len(ids))
	for i, id := range ids {
		items[i] = strconv.Itoa(id)
	}
	return strings.Join(items, ",")
}

func listIdentitySlice[T comparable](values []T, ids map[T]int) string {
	if values == nil {
		return "nil"
	}
	out := make([]int, len(values))
	for i, value := range values {
		out[i] = ids[value]
	}
	return "[" + listIdentities(out) + "]"
}

func listAt(get func() int) (out string) {
	defer func() {
		if recover() != nil {
			out = "panic"
		}
	}()
	return strconv.Itoa(get())
}
