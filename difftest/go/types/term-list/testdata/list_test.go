package types

import (
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTermList(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TERM_LIST"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	wantCount := 73*73*3*2 + 6*6*8
	if override := os.Getenv("GOLEAN_TERM_LIST_COUNT"); override != "" {
		wantCount, err = strconv.Atoi(override)
		if err != nil || wantCount <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	var count int
	if err := dec.Decode(&count); err != nil || count != wantCount {
		t.Fatalf("invalid row count %d: %v", count, err)
	}
	p := NewPackage("p", "pkg")
	candidates := []Type{Typ[Int], Typ[String], NewNamed(NewTypeName(token.NoPos, p, "A", nil), Typ[Int], nil)}
	terms := []*term{
		nil, {}, {tilde: true},
		{typ: candidates[0]}, {tilde: true, typ: candidates[0]},
		{typ: candidates[1]}, {typ: candidates[2]}, {typ: candidates[0]},
		allTermlist[0],
	}
	ids := make(map[*term]int, len(terms))
	for i, term := range terms {
		ids[term] = i
	}
	describe := func(xs termlist) string {
		if len(xs) == 0 && xs != nil {
			t.Fatal("empty computed term list has nonnil backing")
		}
		if len(xs) == 1 && xs[0] == allTermlist[0] && &xs[0] != &allTermlist[0] {
			t.Fatal("shared universe term returned without shared list")
		}
		var out []string
		for _, x := range xs {
			id, ok := ids[x]
			if !ok {
				t.Fatalf("unexpected term allocation %p", x)
			}
			out = append(out, strconv.Itoa(id))
		}
		return strings.Join(out, ",")
	}
	for i := range count {
		var r struct {
			Candidate, Probe, Spare int
			Left, Right             []int
			Want                    string
		}
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		var backing termlist
		if total := len(r.Left) + r.Spare; total > 0 {
			backing = make(termlist, total)
		}
		for j, id := range r.Left {
			backing[j] = terms[id]
		}
		for j := len(r.Left); j < len(backing); j++ {
			backing[j] = terms[7]
		}
		left := backing[:len(r.Left)]
		right := make(termlist, len(r.Right))
		for j, id := range r.Right {
			right[j] = terms[id]
		}
		got := fmt.Sprintf("%s|%t|%t|%s|%s|%s|%s|%t|%t|%t|%t",
			left.String(), left.isEmpty(), left.isAll(), describe(left.norm()),
			describe(left.union(right)), describe(backing), describe(left.intersect(right)),
			left.equal(right), left.includes(candidates[r.Candidate]), left.supersetOf(terms[r.Probe]), left.subsetOf(right))
		if got != r.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, r, got, r.Want)
		}
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
