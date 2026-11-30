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

func TestGoLeanTermAlgebra(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TERM_ALGEBRA"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	wantCount := 27 * 27 * 12
	if override := os.Getenv("GOLEAN_TERM_ALGEBRA_COUNT"); override != "" {
		wantCount, err = strconv.Atoi(override)
		if err != nil || wantCount <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	var count int
	if err := dec.Decode(&count); err != nil || count != wantCount {
		t.Fatalf("invalid row count %d: %v", count, err)
	}
	pkg := NewPackage("p", "packageName")
	named := func(name string, typ Type) *Named {
		return NewNamed(NewTypeName(token.NoPos, pkg, name, nil), typ, nil)
	}
	alias := func(name string, typ Type) *Alias {
		return NewAlias(NewTypeName(token.NoPos, pkg, name, nil), typ)
	}
	a := named("A", Typ[Int])
	candidates := []Type{
		Typ[Int], Typ[String], universeByte, Typ[Uint8],
		a, named("B", Typ[Int]), alias("Alias", a),
		NewPointer(Typ[Int]), NewPointer(Typ[Int]), NewPointer(a),
		named("P", NewPointer(Typ[Int])), alias("I", Typ[Int]),
	}
	terms := []*term{nil, {}, {tilde: true}}
	for _, typ := range candidates {
		terms = append(terms, &term{typ: typ}, &term{tilde: true, typ: typ})
	}
	ids := make(map[*term]int, len(terms))
	for i, term := range terms {
		ids[term] = i
	}
	termID := func(term *term) int {
		if i, ok := ids[term]; ok {
			return i
		}
		t.Fatalf("unexpected allocated result %v", term)
		return -1
	}
	for i := range count {
		var row struct {
			X, Y, Candidate int
			Want            string
		}
		if err := dec.Decode(&row); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		x, y := terms[row.X], terms[row.Y]
		left, right := x.union(y)
		apart := "-"
		if x != nil && y != nil && x.typ != nil && y.typ != nil {
			apart = fmt.Sprint(x.disjoint(y))
		}
		got := fmt.Sprintf("%s|%t|%d,%d|%d|%t|%t|%s",
			x.String(), x.equal(y), termID(left), termID(right), termID(x.intersect(y)),
			x.includes(candidates[row.Candidate]), x.subsetOf(y), apart)
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
