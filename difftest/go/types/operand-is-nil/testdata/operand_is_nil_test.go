package types

import (
	"fmt"
	"go/token"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanOperandIsNil(t *testing.T) {
	if isTypes2 {
		t.Fatal("expected pinned go/types branch")
	}
	canonical := Typ[UntypedNil]
	copied := *canonical
	var typedNil *Basic
	universe := Universe.Lookup("nil").Type()
	catalog := []struct {
		descriptor Type
		canonical  int
	}{
		{nil, 0},
		{typedNil, 0},
		{&copied, 0},
		{Typ[Int], 0},
		{NewAlias(NewTypeName(token.NoPos, nil, "AliasOfUntypedNil", nil), canonical), 0},
		{canonical, 1},
		{universe, 1},
	}
	var rows strings.Builder
	var absent *operand
	func() {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("typed nil operand receiver did not panic with runtime.Error")
			}
		}()
		absent.isNil()
	}()
	fmt.Fprintln(&rows, "-1|panic")
	for _, fixture := range catalog {
		if (fixture.descriptor == canonical) != (fixture.canonical == 1) {
			t.Fatal("fixture type identity disagrees with catalog")
		}
		for mode := range 256 {
			x := &operand{mode_: operandMode(mode), typ_: fixture.descriptor}
			fmt.Fprintf(&rows, "%d %d|%t\n", mode, fixture.canonical, x.isNil())
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_OPERAND_IS_NIL_OUTPUT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
