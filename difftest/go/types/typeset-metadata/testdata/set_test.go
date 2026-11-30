package types

import (
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"os"
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanTypeSetMetadata(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TYPESET_METADATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	wantCount := 73 * 73 * 4 * 2
	if value := os.Getenv("GOLEAN_TYPESET_METADATA_COUNT"); value != "" {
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
	slice := NewSlice(Typ[Int])
	candidates := []Type{Typ[Int], slice, NewNamed(NewTypeName(token.NoPos, pkg, "A", nil), Typ[Int], nil), NewPointer(slice)}
	terms := []*term{nil, {}, {typ: candidates[0]}, {tilde: true, typ: candidates[0]},
		{typ: candidates[1]}, {tilde: true, typ: candidates[1]}, {typ: candidates[2]}, {typ: candidates[3]}}
	a := NewFunc(token.NoPos, pkg, "A", NewSignatureType(nil, nil, nil, nil, nil, false))
	param := NewVar(token.NoPos, pkg, "x", Typ[Int])
	result := NewVar(token.NoPos, nil, "", Typ[Bool])
	b := NewFunc(token.NoPos, pkg, "b", NewSignatureType(nil, nil, nil, NewTuple(param), NewTuple(result), false))
	methods := [][]*Func{nil, {a}, {a, b}, {b}}
	makeSet := func(ids []int, methodID int, comparable bool) *_TypeSet {
		termsList := make(termlist, len(ids))
		for i, id := range ids {
			termsList[i] = terms[id]
		}
		return &_TypeSet{terms: termsList, methods: methods[methodID], comparable: comparable}
	}
	for i := range count {
		var row struct {
			LeftMethods, RightMethods, Comparable, Seen int
			Left, Right                                 []int
			Want                                        string
		}
		if err := dec.Decode(&row); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		left := makeSet(row.Left, row.LeftMethods, row.Comparable != 0)
		right := makeSet(row.Right, row.RightMethods, row.Comparable == 0)
		var seen map[Type]bool
		if row.Seen != 0 {
			seen = make(map[Type]bool)
		}
		if row.Seen >= 2 {
			seen[slice] = row.Seen == 2
		}
		answer := func() (out string) {
			defer func() {
				if p := recover(); p != nil {
					if _, ok := p.(runtime.Error); ok {
						out = "panic"
					} else {
						panic(p)
					}
				}
			}()
			return fmt.Sprint(left.IsComparable(seen))
		}()
		seenText := "-"
		if seen != nil {
			for typ := range seen {
				known := false
				for _, candidate := range candidates {
					known = known || candidate == typ
				}
				if !known {
					t.Fatalf("unexpected type visited: %v", typ)
				}
			}
			buf := make([]byte, len(candidates))
			for j, candidate := range candidates {
				b, ok := seen[candidate]
				buf[j] = '-'
				if ok {
					buf[j] = '0'
					if b {
						buf[j] = '1'
					}
				}
			}
			seenText = string(buf)
		}
		got := fmt.Sprintf("%s|%s|%s|%t", left.String(), answer, seenText, left.subsetOf(right))
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
