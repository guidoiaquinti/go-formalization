package types

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypeSetViews(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TYPE_SET_VIEWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	named := NewNamed(NewTypeName(1, nil, "T", nil), Typ[Int], nil)
	pool := []Type{Typ[Int], named, NewSlice(Typ[Bool]), NewAlias(NewTypeName(1, nil, "A", nil), named)}
	ids := map[Type]int{nil: 0}
	for i, value := range pool {
		ids[value] = i + 1
	}
	methods := []*Func{
		NewFunc(1, nil, "M", NewSignatureType(nil, nil, nil, nil, nil, false)),
		NewFunc(1, nil, "N", NewSignatureType(nil, nil, nil, nil, nil, false)),
	}
	for i := 0; ; i++ {
		var row struct {
			Top, Comparable, Methods, Stop int
			Codes                          []int
			Want                           string
		}
		if err := dec.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no type set fixtures")
			}
			t.Logf("pinned type-set methods matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		set := &_TypeSet{methods: methods[:row.Methods], comparable: row.Comparable != 0}
		termIDs := map[*term]int{nil: 0}
		if row.Top != 0 {
			set.terms = allTermlist
		} else {
			for j, code := range row.Codes {
				item := &term{tilde: code >= 4, typ: pool[code%4]}
				termIDs[item] = j + 1
				set.terms = append(set.terms, item)
			}
		}
		p := NewTypeParam(NewTypeName(1, nil, "P", nil), &Interface{tset: set})
		readTerms := func(run func(func(*term) bool) bool) string {
			var seen []string
			ok := run(func(item *term) bool {
				id, found := termIDs[item]
				if !found {
					t.Fatalf("row %d returned unknown term", i)
				}
				seen = append(seen, strconv.Itoa(id))
				return len(seen) <= row.Stop
			})
			return fmt.Sprintf("%t:%s", ok, strings.Join(seen, ","))
		}
		readPairs := func(run func(func(Type, Type) bool) bool) string {
			var seen []string
			ok := run(func(original, underlying Type) bool {
				a, aOK := ids[original]
				b, bOK := ids[underlying]
				if !aOK || !bOK {
					t.Fatalf("row %d returned unknown term type", i)
				}
				seen = append(seen, fmt.Sprintf("%d/%d", a, b))
				return len(seen) <= row.Stop
			})
			return fmt.Sprintf("%t:%s", ok, strings.Join(seen, ","))
		}
		got := fmt.Sprintf("%t|%t|%t|%t|%s|%s|%s|%s", set.IsEmpty(), set.IsMethodSet(), set.IsAll(), set.hasTerms(),
			readTerms(set.is), readPairs(set.all), readTerms(p.is), readPairs(p.typeset))
		if got != row.Want {
			t.Fatalf("row %d (%+v): Go %q, want %q", i, row, got, row.Want)
		}
	}
}
