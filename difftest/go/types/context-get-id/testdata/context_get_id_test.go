package types

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesContextGetID(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CONTEXT_GET_ID"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	a, b := NewSlice(Typ[Int]), NewSlice(Typ[Int])
	if a == b || !Identical(a, b) {
		t.Fatal("wanted genuinely distinct, structurally identical types")
	}
	var typedNil *Basic
	keys := []Type{a, b, Typ[Int], nil, typedNil}
	type action struct{ context, key int }
	add := func(actions []action) {
		t.Helper()
		contexts := [2]*Context{NewContext(), NewContext()}
		var distinct [2][]int
		check := func(c int) string {
			ctx := contexts[c]
			if ctx.nextID != len(distinct[c]) || len(ctx.originIDs) != len(distinct[c]) {
				t.Fatalf("context %d: unexpected ID map state after %v", c, actions)
			}
			ids := make([]string, len(keys))
			for index, key := range keys {
				actual, found := ctx.originIDs[key]
				want := slices.Index(distinct[c], index)
				if found != (want >= 0) || found && actual != want {
					t.Fatalf("context %d key %d changed after %v", c, index, actions)
				}
				ids[index] = "-"
				if found {
					ids[index] = strconv.Itoa(actual)
				}
			}
			return fmt.Sprintf("%d:%s", ctx.nextID, strings.Join(ids, ","))
		}
		fmt.Fprint(rows, len(actions))
		results := make([]string, 0, len(actions))
		for _, step := range actions {
			fmt.Fprintf(rows, " %d %d", step.context, step.key)
			want := slices.Index(distinct[step.context], step.key)
			if want < 0 {
				want = len(distinct[step.context])
				distinct[step.context] = append(distinct[step.context], step.key)
			}
			got := contexts[step.context].getID(keys[step.key])
			if got != want {
				t.Fatalf("step %+v returned %d, want ordinal %d", step, got, want)
			}
			results = append(results, strconv.Itoa(got))
			for c := range contexts {
				check(c)
			}
		}
		fmt.Fprintf(rows, "|%s;%s;%s\n", strings.Join(results, ","), check(0), check(1))
	}
	var visit func([]action, int)
	visit = func(trace []action, remaining int) {
		if remaining == 0 {
			add(trace)
			return
		}
		for c := range 2 {
			for key := range keys {
				visit(append(trace, action{c, key}), remaining-1)
			}
		}
	}
	for length := range 5 {
		visit(nil, length)
	}
	add([]action{{0, 0}, {0, 1}, {0, 2}, {0, 3}, {0, 4}, {0, 0}, {1, 4}, {1, 0}, {0, 4}, {1, 4}})
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
