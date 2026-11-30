package types

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type aggregateField struct{ Name, Package int }
type aggregateFixture struct {
	Live, FieldPresent, TagPresent, Index, Stop int
	Fields                                      []aggregateField
	Tags                                        []int
	Want                                        string
}

var aggregateTags = []string{"", "\xff\x00", "x\""}
var aggregateNames = []string{"", "a", "A", "_", "α", "Α", "\xff\x00a"}

func TestGoLeanAggregateTypes(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_AGGREGATE_TYPES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for row := 0; ; row++ {
		var c aggregateFixture
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned native rows per declaration", row)
				return
			}
			t.Fatal(err)
		}
		got, want := observeAggregate(c), aggregateOracle(c)
		if got != c.Want || got != want {
			t.Fatalf("row %d %+v: Go %q Lean %q oracle %q", row, c, got, c.Want, want)
		}
	}
}

func observeAggregate(c aggregateFixture) string {
	pkgs := []*Package{nil, NewPackage("", "same"), NewPackage("p", "same"), NewPackage("q", "same")}
	vars := make([]*Var, len(c.Fields))
	for i, f := range c.Fields {
		if f.Name < 7 {
			vars[i] = NewField(0, pkgs[f.Package], aggregateNames[f.Name], Typ[Int], false)
		}
	}
	var fs []*Var
	if c.FieldPresent != 0 {
		fs = append(make([]*Var, 0, len(vars)), vars...)
	}
	var tags []string
	if c.TagPresent != 0 {
		tags = make([]string, len(c.Tags))
		for i, m := range c.Tags {
			tags[i] = aggregateTags[m]
		}
	}
	id := func(v *Var) string {
		if v == nil {
			return "nil"
		}
		for i, p := range vars {
			if p == v {
				return strconv.Itoa(i + 10)
			}
		}
		return "wrong"
	}
	list := func(v []*Var) string {
		parts := make([]string, len(v))
		for i, x := range v {
			parts[i] = id(x)
		}
		return strings.Join(parts, ",")
	}
	state := func(s *Struct) string {
		return fmt.Sprintf("%t:%s:%t", s.fields != nil, list(s.fields), s.tags != nil)
	}
	created := aggregateRead(func() string {
		got := NewStruct(fs, tags)
		if got == NewStruct(fs, tags) {
			panic("constructor reused identity")
		}
		if len(fs) > 0 {
			old := fs[0]
			fs[0] = nil
			if got.Field(0) != nil {
				panic("constructor copied field slice")
			}
			fs[0] = old
		}
		if len(tags) > 0 {
			old := tags[0]
			tags[0] = "edited"
			if got.Tag(0) != "edited" {
				panic("constructor copied tags")
			}
			tags[0] = old
		}
		return state(got)
	})
	tuple := NewTuple(vars...)
	newT := "nil"
	if tuple != nil {
		if tuple == NewTuple(vars...) {
			panic("tuple reused identity")
		}
		newT = list(tuple.vars)
		old := vars[0]
		replacement := new(Var)
		vars[0] = replacement
		if tuple.At(0) != replacement {
			panic("tuple copied variable slice")
		}
		vars[0] = old
	}
	var s *Struct
	var t *Tuple
	if c.Live != 0 {
		s, t = &Struct{fields: fs, tags: tags}, &Tuple{vars: vars}
	}
	sseq, tseq := s.Fields(), t.Variables()
	sunder, tunder := "typedNil", "typedNil"
	if actual, ok := s.Underlying().(*Struct); !ok || actual != s {
		panic("wrong struct interface")
	}
	if actual, ok := t.Underlying().(*Tuple); !ok || actual != t {
		panic("wrong tuple interface")
	}
	if s != nil {
		sunder, tunder = "31", "32"
	}
	iter := func(seq func(func(*Var) bool)) string {
		return aggregateRead(func() string {
			var result []*Var
			seq(func(v *Var) bool { result = append(result, v); return len(result) <= c.Stop })
			return list(result)
		})
	}
	return strings.Join([]string{created, aggregateRead(func() string { return strconv.Itoa(s.NumFields()) }),
		aggregateRead(func() string { return id(s.Field(c.Index)) }), aggregateRead(func() string { return aggregateWire(s.Tag(c.Index)) }),
		sunder, iter(sseq), aggregateRead(func() string {
			if s == nil {
				s.markComplete()
			}
			copy := *s
			copy.markComplete()
			return state(&copy)
		}), newT, strconv.Itoa(t.Len()), aggregateRead(func() string { return id(t.At(c.Index)) }), tunder, iter(tseq)}, "|")
}

func aggregateRead(f func() string) (result string) {
	defer func() {
		if p := recover(); p != nil {
			switch e := p.(type) {
			case runtime.Error:
				if strings.Contains(e.Error(), "index out of range") {
					result = "bounds"
				} else if strings.Contains(e.Error(), "nil pointer") {
					result = "nilpanic"
				} else {
					panic(p)
				}
			case string:
				switch e {
				case "multiple fields with the same name":
					result = "duplicate"
				case "more tags than fields":
					result = "excess"
				default:
					panic(p)
				}
			default:
				panic(p)
			}
		}
	}()
	return f()
}

func aggregateWire(s string) string {
	out := make([]string, len(s))
	for i, b := range []byte(s) {
		out[i] = strconv.Itoa(int(b))
	}
	return strings.Join(out, ",")
}

func aggregateOracle(c aggregateFixture) string {
	var ids []string
	for i, f := range c.Fields {
		id := "nil"
		if f.Name < 7 {
			id = strconv.Itoa(i + 10)
		}
		ids = append(ids, id)
	}
	var fields []string
	var tags []int
	if c.FieldPresent != 0 {
		fields = ids
	}
	if c.TagPresent != 0 {
		tags = c.Tags
	}
	initialized := fmt.Sprintf("true:%s:%t", strings.Join(fields, ","), c.TagPresent != 0)
	created := initialized
	if len(tags) > len(fields) {
		created = "excess"
	}
	seen := map[string]bool{}
	for _, f := range c.Fields[:len(fields)] {
		if f.Name == 7 {
			created = "nilpanic"
			break
		}
		if f.Name == 3 {
			continue
		}
		key := aggregateNames[f.Name]
		if f.Name != 2 && f.Name != 5 {
			key = []string{"_", "_", "p", "q"}[f.Package] + "." + key
		}
		if seen[key] {
			created = "duplicate"
			break
		}
		seen[key] = true
	}
	tup := "nil"
	if len(ids) > 0 {
		tup = strings.Join(ids, ",")
	}
	if c.Live == 0 {
		return strings.Join([]string{created, "nilpanic", "nilpanic", "nilpanic", "typedNil", "nilpanic", "nilpanic", tup, "0", "nilpanic", "typedNil", ""}, "|")
	}
	at := func(values []string) string {
		if c.Index < 0 || c.Index >= len(values) {
			return "bounds"
		}
		return values[c.Index]
	}
	tag := ""
	if c.Index < 0 {
		tag = "bounds"
	} else if c.Index < len(tags) {
		tag = aggregateWire(aggregateTags[tags[c.Index]])
	}
	yield := func(values []string) string { return strings.Join(values[:min(len(values), c.Stop+1)], ",") }
	return strings.Join([]string{created, strconv.Itoa(len(fields)), at(fields), tag, "31", yield(fields), initialized,
		tup, strconv.Itoa(len(ids)), at(ids), "32", yield(ids)}, "|")
}
