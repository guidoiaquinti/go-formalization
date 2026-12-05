package types

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesSubsterVar(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_SUBSTER_VAR"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	bound := NewInterfaceType(nil, nil).Complete()
	p := NewTypeParam(NewTypeName(1, nil, "P", nil), bound)
	q := NewTypeParam(NewTypeName(2, nil, "Q", nil), bound)
	i, s := Typ[Int], Typ[String]
	pkg := NewPackage("probe/subster-var", "probe")
	paired := substMap{p: q, q: s}
	original := NewVar(3, pkg, "original", p)
	pkg.Scope().Insert(original)
	instanceRoot := NewVar(4, pkg, "instance", p)
	instance := *instanceRoot
	instance.typ = q
	instance.origin = instanceRoot
	embedded := NewField(5, pkg, "P", p, true)
	plain := NewVar(6, pkg, "plain", i)
	aggregate := NewParam(7, pkg, "aggregate", NewSlice(p))
	invalid := NewVar(8, pkg, "invalid", nil)
	cases := []struct {
		source    *Var
		mapping   substMap
		expected  Type
		freshType bool
	}{
		{original, nil, p, false},
		{original, substMap{p: p}, p, false},
		{original, substMap{p: nil}, p, false},
		{original, substMap{q: i}, p, false},
		{original, paired, q, false},
		{original, substMap{p: i}, i, false},
		{&instance, nil, q, false},
		{&instance, substMap{p: s}, q, false},
		{&instance, paired, s, false},
		{&instance, substMap{q: p}, p, false},
		{embedded, nil, p, false},
		{embedded, paired, q, false},
		{plain, nil, i, false},
		{plain, paired, i, false},
		{aggregate, nil, aggregate.typ, false},
		{aggregate, paired, NewSlice(q), true},
	}
	identities := map[any]int{}
	id := func(v any) int {
		if v == nil {
			return 0
		}
		if num, ok := identities[v]; ok {
			return num
		}
		num := len(identities) + 1
		identities[v] = num
		return num
	}
	originID := func(v *Var) int {
		if v == nil {
			return 0
		}
		return id(v)
	}
	metadata := func(v *Var) []int {
		flag := 0
		if v.embedded {
			flag = 1
		}
		return []int{id(v.parent), int(v.pos), id(v.pkg), id(v.name), int(v.order_), int(v.scopePos_), int(v.kind), flag}
	}
	for index, c := range cases {
		subst := subster{smap: c.mapping, ctxt: NewContext()}
		before := *c.source
		got := subst.var_(c.source)
		if got == nil || *c.source != before {
			t.Fatalf("fixture %d: nil result or mutated source", index)
		}
		changed := c.freshType || c.source.typ != c.expected
		if (got != c.source) != changed {
			t.Fatalf("fixture %d: wrong Var identity", index)
		}
		expected := before
		if changed {
			if got == c.source.origin {
				t.Fatalf("fixture %d: aliased stored origin", index)
			}
			expected.origin = c.source
			if before.origin != nil {
				expected.origin = before.origin
			}
			expected.typ = c.expected
		}
		if c.freshType {
			if !Identical(got.typ, c.expected) || got.typ == c.expected || got.typ == before.typ {
				t.Fatalf("fixture %d: wrong recreated type", index)
			}
			expected.typ = got.typ
		}
		if *got != expected {
			t.Fatalf("fixture %d: wrong clone metadata, type or origin", index)
		}
		expectedType := id(c.expected)
		fmt.Fprintf(rows, "%d %d %d %d", id(c.source), id(before.typ), originID(before.origin), expectedType)
		for _, n := range metadata(c.source) {
			fmt.Fprintf(rows, " %d", n)
		}
		storage := "kept"
		if changed {
			storage = "new"
		}
		observedType := id(got.typ)
		if c.freshType {
			observedType = expectedType
		}
		values := []int{observedType, originID(got.origin)}
		values = append(values, metadata(got)...)
		fields := make([]string, len(values))
		for j, n := range values {
			fields[j] = strconv.Itoa(n)
		}
		fmt.Fprintf(rows, "|%s:%s\n", storage, strings.Join(fields, ","))
	}
	for _, mapping := range []substMap{nil, paired} {
		subst := subster{smap: mapping, ctxt: NewContext()}
		if got := subst.var_(nil); got != nil {
			t.Fatalf("nil source returned %v", got)
		}
		fmt.Fprintln(rows, "-1 0 0 -1|nil")
		func() {
			defer func() {
				if got := recover(); got != "nil typ" {
					t.Fatalf("nil Type panicked %T %v", got, got)
				}
				fmt.Fprintf(rows, "%d 0 0 -1|nil typ\n", id(invalid))
			}()
			subst.var_(invalid)
		}()
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
