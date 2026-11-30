package types

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanUnionTerms(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_UNION_TERMS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	types := []Type{nil, Typ[Int], Typ[String], NewPointer(Typ[Int]), Typ[Bool]}
	typeIDs := map[Type]int{}
	for i, ty := range types {
		typeIDs[ty] = i
	}
	var terms [8]*Term
	termIDs := map[*Term]int{}
	for i := range terms {
		terms[i] = NewTerm(i%2 != 0, types[i/2+1])
		termIDs[terms[i]] = i
	}
	for i := 0; ; i++ {
		var row struct {
			Tilde, TypeID, Index, Stop int
			IDs                        []int
			Want                       string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows", i)
				return
			}
			t.Fatal(err)
		}
		term := NewTerm(row.Tilde != 0, types[row.TypeID])
		var nilTerm *Term
		got := fmt.Sprintf("%t,%d|%t|%d|%s:%s", term.tilde, typeIDs[term.typ], term.Tilde(), typeIDs[term.Type()], term.String(), nilTerm.String())
		entries := make([]*Term, len(row.IDs))
		for j, id := range row.IDs {
			entries[j] = terms[id]
		}
		got += "|" + observeUnion(entries, row.Index, row.Stop, termIDs)
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q Lean %q", i, row, got, row.Want)
		}
	}
}

func observeUnion(entries []*Term, index, stop int, ids map[*Term]int) (out string) {
	defer func() {
		if p := recover(); p != nil {
			if p != "empty union" {
				panic(p)
			}
			out = "panic"
		}
	}()
	u := NewUnion(entries)
	constructor := "copied"
	if len(entries) > 0 && &u.terms[0] == &entries[0] {
		constructor = "shared"
	}
	indexed := func() (out string) {
		defer func() {
			if recover() != nil {
				out = "panic"
			}
		}()
		return strconv.Itoa(ids[u.Term(index)])
	}()
	var yielded []string
	for term := range u.Terms() {
		yielded = append(yielded, strconv.Itoa(ids[term]))
		if len(yielded) > stop {
			break
		}
	}
	identity := 0
	if u.Underlying() == u {
		identity = 1
	}
	return fmt.Sprintf("%s|%d|%s|%s|%d|%s", constructor, u.Len(), indexed, strings.Join(yielded, ","), identity, u.String())
}
