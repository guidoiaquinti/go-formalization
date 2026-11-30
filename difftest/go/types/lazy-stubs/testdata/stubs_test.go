package types

import (
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"math"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanLazyStubs(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_LAZY_STUBS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	wantCount := 15 * 5 * 3
	if value := os.Getenv("GOLEAN_LAZY_STUBS_COUNT"); value != "" {
		wantCount, err = strconv.Atoi(value)
		if err != nil || wantCount < 1 {
			t.Fatalf("invalid requested row count %q", value)
		}
	}
	var count int
	if err := dec.Decode(&count); err != nil || count != wantCount {
		t.Fatalf("invalid row count %d: %v", count, err)
	}
	scope := NewScope(nil, 1, 2, "enclosing")
	pkg := NewPackage("p", "pkg")
	name := "object"
	preloaded := NewVar(token.NoPos, pkg, "preloaded", Typ[String])
	parents := []*Scope{nil, scope, NewScope(scope, 1, 2, "nested")}
	pkgs := []*Package{nil, pkg, NewPackage("q", "other")}
	typeArgs := []Type{nil, Typ[Bool], NewSlice(Typ[Int])}
	positions := []token.Pos{token.NoPos, 10, 99}
	orders := []uint32{0, 1, math.MaxUint32}
	for i := range count {
		var row struct {
			Op, Shape, Aux int
			Want           string
		}
		if err := dec.Decode(&row); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		calls := 0
		resolveResult := NewVar(token.NoPos, pkg, name, Typ[Int])
		var lazy *lazyObject
		if row.Shape != 0 {
			lazy = &lazyObject{resolve: func() Object {
				calls++
				return resolveResult
			}}
			if row.Shape != 1 {
				lazy.parent = scope
			}
			if row.Shape == 3 {
				lazy.obj = preloaded
			}
			if row.Shape == 4 && resolve(name, lazy) != resolveResult {
				t.Fatal("fixture failed to resolve")
			}
		}
		invoke := []func(){
			func() { lazy.Parent() }, func() { lazy.Pos() }, func() { lazy.Pkg() },
			func() { lazy.Name() }, func() { lazy.Type() }, func() { lazy.Exported() },
			func() { lazy.Id() }, func() { _ = lazy.String() }, func() { lazy.order() },
			func() { lazy.setType(typeArgs[row.Aux]) }, func() { lazy.setOrder(orders[row.Aux]) },
			func() { lazy.setParent(parents[row.Aux]) },
			func() { lazy.sameId(pkgs[row.Aux], name, row.Aux != 0) },
			func() { lazy.scopePos() }, func() { lazy.setScopePos(positions[row.Aux]) },
		}
		message := func() (out string) {
			defer func() {
				r := recover()
				if text, ok := r.(string); ok {
					out = text
				} else if r != nil {
					panic(r)
				}
			}()
			invoke[row.Op]()
			return "returned"
		}()
		state := "nil"
		if lazy != nil {
			parent, cached := 0, 0
			switch lazy.parent {
			case scope:
				parent = 1
			case nil:
			default:
				t.Fatal("stub replaced parent")
			}
			switch lazy.obj {
			case preloaded:
				cached = 2
			case resolveResult:
				cached = 3
			case nil:
			default:
				t.Fatal("stub replaced cached object")
			}
			resolved := row.Shape == 4
			if resolved && calls != 1 || !resolved && calls != 0 {
				t.Fatal("stub changed resolution count")
			}
			state = fmt.Sprintf("%d:%d:%t", parent, cached, resolved)
			if resolve(name, lazy) != resolveResult || calls != 1 || resolveResult.Parent() != lazy.parent {
				t.Fatal("stub changed deferred resolution")
			}
		}
		got := message + "|" + state
		if got != row.Want {
			t.Fatalf("row %d %+v: native %q, Lean %q", i, row, got, row.Want)
		}
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
