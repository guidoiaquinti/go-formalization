package types

import (
	"bufio"
	"bytes"
	"fmt"
	"go/token"
	"os"
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanTypesObjectCmp(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_OBJECT_CMP"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	names := []struct {
		name     string
		exported bool
	}{
		{"A", true}, {"Ab", true}, {"Z", true}, {"Éclair", true}, {"Ωmega", true}, {"Ä", true},
		{"_", false}, {"a", false}, {"ab", false}, {"z", false}, {"éclair", false}, {"名", false},
	}
	packages := []*Package{nil, NewPackage("", "empty"), NewPackage("a/first", "first"),
		NewPackage("a/first", "second"), NewPackage("a/é", "unicode"), NewPackage("z/last", "last")}
	type fixture struct {
		object     *object
		exported   bool
		name       string
		hasPackage bool
		pkg        string
	}
	fixtures := []fixture{{}}
	for _, n := range names {
		if token.IsExported(n.name) != n.exported {
			t.Fatalf("incorrect lexical fixture for %q", n.name)
		}
		for _, pkg := range packages {
			for duplicate := range 2 {
				variable := NewVar(token.Pos(duplicate+1), pkg, n.name, Typ[Int])
				path := ""
				if pkg != nil {
					path = pkg.Path()
				}
				fixtures = append(fixtures, fixture{&variable.object, n.exported, n.name, pkg != nil, path})
			}
		}
	}
	writeObject := func(id int, w fixture) {
		if w.object == nil {
			fmt.Fprint(rows, " -1")
			return
		}
		exported := 0
		if w.exported {
			exported = 1
		}
		pkgLen := -1
		if w.hasPackage {
			pkgLen = len(w.pkg)
		}
		fmt.Fprintf(rows, " %d %d %d %d", id, exported, len(w.name), pkgLen)
		for _, s := range []string{w.name, w.pkg} {
			for i := range len(s) {
				fmt.Fprintf(rows, " %d", s[i])
			}
		}
	}
	expected := func(a, b fixture) (int, bool) {
		if a.object == b.object {
			return 0, false
		}
		if a.object == nil {
			return -1, false
		}
		if b.object == nil {
			return 1, false
		}
		rank := func(w fixture) int {
			if w.exported {
				return 0
			}
			return 1
		}
		if ra, rb := rank(a), rank(b); ra != rb {
			return ra - rb, false
		}
		if n := bytes.Compare([]byte(a.name), []byte(b.name)); n != 0 {
			return n, false
		}
		if a.exported {
			return 0, false
		}
		if !a.hasPackage || !b.hasPackage {
			return 0, true
		}
		return bytes.Compare([]byte(a.pkg), []byte(b.pkg)), false
	}
	for i, a := range fixtures {
		for j, b := range fixtures {
			want, panicExpected := expected(a, b)
			var got int
			var raised any
			func() {
				defer func() { raised = recover() }()
				got = a.object.cmp(b.object)
			}()
			outcome := strconv.Itoa(got)
			if panicExpected {
				if _, ok := raised.(runtime.Error); !ok {
					t.Fatalf("pair %d/%d: expected nil-package panic, got %T %v", i, j, raised, raised)
				}
				outcome = "panic"
			} else if raised != nil || got != want {
				t.Fatalf("pair %d/%d: got %d panic %v, want %d", i, j, got, raised, want)
			}
			writeObject(i, a)
			writeObject(j, b)
			fmt.Fprintf(rows, "|%s\n", outcome)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
