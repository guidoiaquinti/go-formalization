package types

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"os"
	"testing"
)

func TestGoLeanFunctionName(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FUNCTION_NAME"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	var count int
	if err := dec.Decode(&count); err != nil || count <= 0 {
		t.Fatalf("invalid row count %d: %v", count, err)
	}
	packages := []*Package{nil, NewPackage("domain/pkg", "different"), NewPackage("", "empty")}
	recvPkg := NewPackage("lib/recv", "receiver")
	named := NewNamed(NewTypeName(token.NoPos, recvPkg, "T", nil), Typ[Int], nil)
	alias := NewAlias(NewTypeName(token.NoPos, recvPkg, "Alias", nil), named)
	method := NewFunc(token.NoPos, recvPkg, "Method", NewSignatureType(nil, nil, nil, nil, nil, false))
	iface := NewInterfaceType([]*Func{method}, nil)
	recvTypes := []Type{nil, iface, named, NewPointer(named), alias, Typ[Int], NewMap(named, named)}
	names := []string{"", "F", "λ.限"}
	initials := []string{"", "prefix:", "→"}
	qualifiers := []string{"", "qual", "", "λ"}
	for i := range count {
		var c struct {
			Op, Kind, Receiver, Package, Qualifier, Name, Initial int
			Want                                                  string
		}
		if err := dec.Decode(&c); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		var sig *Signature
		if c.Kind == 1 {
			var recv *Var
			if typ := recvTypes[c.Receiver]; typ != nil {
				recv = NewVar(token.NoPos, recvPkg, "self", typ)
			}
			sig = NewSignatureType(recv, nil, nil, nil, nil, false)
		}
		fn := NewFunc(token.NoPos, packages[c.Package], names[c.Name], sig)
		if c.Kind == 2 {
			fn.typ = Typ[Int]
		}
		var qf Qualifier
		calls := 0
		if c.Qualifier != 0 {
			qf = func(pkg *Package) string {
				expected := fn.pkg
				if c.Kind == 1 && c.Receiver != 0 {
					expected = recvPkg
				}
				if pkg != expected {
					t.Fatalf("row %d: unexpected qualifier package %v", i, pkg)
				}
				calls++
				return qualifiers[c.Qualifier]
			}
		}
		buf := bytes.NewBufferString(initials[c.Initial])
		var full string
		panicked := func() (panicked bool) {
			defer func() { panicked = recover() != nil }()
			if c.Op == 0 {
				writeFuncName(buf, fn, qf)
			} else {
				full = fn.FullName()
			}
			return false
		}()
		result := buf.String()
		if c.Op != 0 {
			result = full
		}
		if got := fmt.Sprintf("%t:%d:%s", panicked, calls, result); got != c.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, c, got, c.Want)
		}
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
