package types

import (
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanDefaultNumeric(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DEFAULT_NUMERIC"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	wantCount := 37 * 37
	if value := os.Getenv("GOLEAN_DEFAULT_NUMERIC_COUNT"); value != "" {
		wantCount, err = strconv.Atoi(value)
		if err != nil || wantCount < 1 {
			t.Fatalf("invalid requested row count %q", value)
		}
	}
	var count int
	if err := dec.Decode(&count); err != nil || count != wantCount {
		t.Fatalf("invalid row count %d: %v", count, err)
	}
	pkg := NewPackage("p", "pkg")
	types := []Type{nil}
	for _, ty := range Typ {
		types = append(types, ty)
	}
	types = append(types,
		universeByte, universeRune, (*Basic)(nil),
		&Basic{kind: UntypedInt, info: IsInteger | IsUntyped, name: "synthetic-int"},
		&Basic{kind: UntypedRune, name: "synthetic-rune-without-flags"},
		&Basic{kind: -1, info: IsFloat | IsUntyped, name: "synthetic-negative-kind"},
		NewPointer(Typ[Int]), NewPointer(Typ[Int]),
		NewNamed(NewTypeName(token.NoPos, pkg, "N", nil), Typ[Int], nil),
		NewAlias(NewTypeName(token.NoPos, pkg, "A", nil), Typ[Int]),
	)
	ids := make(map[Type]int, len(types))
	for i, typ := range types {
		if _, duplicate := ids[typ]; duplicate {
			t.Fatalf("duplicate native identity at %d", i)
		}
		ids[typ] = i
	}
	typeID := func(typ Type) int {
		if id, ok := ids[typ]; ok {
			return id
		}
		t.Fatalf("unexpected result type %T", typ)
		return -1
	}
	for i := range count {
		var r struct {
			X, Y int
			Want string
		}
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		x, y := types[r.X], types[r.Y]
		got := fmt.Sprintf("%d:%d", typeID(Default(x)), typeID(maxType(x, y)))
		if got != r.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, r, got, r.Want)
		}
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
