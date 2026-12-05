package doc

import (
	"go/ast"
	"slices"
	"testing"
)

func TestGoLeanSortedIdentReview(t *testing.T) {
	t.Run("sortedKeys", func(t *testing.T) {
		values := map[string]int{"a\x00": 4, "": 9, "\xff": 3, "a": 8, "é": 1, "\x80": 7}
		want := []string{"", "a", "a\x00", "\x80", "é", "\xff"}
		got := sortedKeys(values)
		if !slices.Equal(got, want) || len(got) != cap(got) {
			t.Fatalf("sortedKeys = %q, cap %d, want %q and exact capacity", got, cap(got), want)
		}
		got[1] = "changed"
		if !slices.Equal(sortedKeys(values), want) {
			t.Fatal("returned slice changed later results")
		}
		if empty := sortedKeys(nil); empty == nil || len(empty) != 0 || cap(empty) != 0 {
			t.Fatalf("nil map returned %#v, cap %d", empty, cap(empty))
		}
	})
	t.Run("filterIdentList", func(t *testing.T) {
		a, lower, b, spare := ast.NewIdent("A"), ast.NewIdent("b"), ast.NewIdent("Édit"), ast.NewIdent("Spare")
		backing := []*ast.Ident{lower, a, lower, b, spare}
		got := filterIdentList(backing[:4])
		want := []*ast.Ident{a, b}
		if !slices.Equal(got, want) || len(got) != 2 || cap(got) != len(backing) || &got[0] != &backing[0] ||
			!slices.Equal(backing, []*ast.Ident{a, b, lower, b, spare}) {
			t.Fatalf("filterIdentList = %v, cap %d, backing %v", got, cap(got), backing)
		}
	})
	t.Run("updateIdentList", func(t *testing.T) {
		lower, upper, spare := ast.NewIdent("x"), ast.NewIdent("Z"), ast.NewIdent("spare")
		backing := []*ast.Ident{lower, upper, lower, spare}
		if !updateIdentList(backing[:3]) ||
			!slices.Equal(backing, []*ast.Ident{underscore, upper, underscore, spare}) || lower.Name != "x" {
			t.Fatalf("updateIdentList backing = %v, original lower = %q", backing, lower.Name)
		}
		defer func() {
			if recover() == nil || backing[0] != underscore {
				t.Fatal("expected reached nil panic after the prefix replacement")
			}
		}()
		backing[0], backing[1] = lower, nil
		updateIdentList(backing[:2])
	})
}
