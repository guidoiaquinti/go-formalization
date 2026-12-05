package types

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanTypesNilString(t *testing.T) {
	var rows strings.Builder
	add := func(obj *Nil, scoped bool) {
		t.Helper()
		got := obj.String()
		if got != "nil" {
			t.Fatalf("name %q in scope %t: got %q, want nil", obj.Name(), scoped, got)
		}
		hasType, inScope := 0, 0
		if obj.Type() != nil {
			hasType = 1
		}
		if scoped {
			inScope = 1
		}
		fmt.Fprintf(&rows, "1 %d %d", hasType, inScope)
		for _, point := range obj.Name() {
			fmt.Fprintf(&rows, " %d", point)
		}
		fmt.Fprintf(&rows, "|%s\n", got)
	}
	add(Universe.Lookup("nil").(*Nil), true)
	for _, name := range []string{"nil", "alternate", "名"} {
		for _, typ := range []Type{nil, Typ[Int]} {
			for scopeCase := range 3 {
				obj := &Nil{object{pos: 42, name: name, typ: typ}}
				if scopeCase != 0 {
					obj.pkg = NewPackage("probe/nil-fixture", "fixture")
				}
				if scopeCase == 2 {
					obj.pkg.Scope().Insert(obj)
				}
				add(obj, scopeCase == 2)
			}
		}
	}
	func() {
		defer func() {
			if raised := recover(); raised != nil {
				if _, ok := raised.(runtime.Error); ok {
					fmt.Fprintln(&rows, "0|panic")
					return
				}
				t.Fatalf("nil receiver panic: %T %v", raised, raised)
			}
			t.Fatal("nil receiver returned normally")
		}()
		_ = (*Nil)(nil).String()
	}()
	if err := os.WriteFile(os.Getenv("GOLEAN_TYPES_NIL_STRING"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
