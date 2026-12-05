package types

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesSubsterFunc(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_SUBSTER_FUNC"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	bound := NewInterfaceType(nil, nil).Complete()
	p := NewTypeParam(NewTypeName(1, nil, "P", nil), bound)
	q := NewTypeParam(NewTypeName(2, nil, "Q", nil), bound)
	i, s := Typ[Int], Typ[String]
	pkg := NewPackage("probe/subster-func", "probe")
	paired := substMap{p: q, q: s}
	sig := func(recv *Var, input, output Type, variadic bool) *Signature {
		return NewSignatureType(recv, nil, nil, NewTuple(NewParam(3, pkg, "input", input)),
			NewTuple(NewParam(4, pkg, "output", output)), variadic)
	}
	original := NewFunc(5, pkg, "original", sig(nil, p, q, false))
	pkg.Scope().Insert(original)
	instanceRoot := NewFunc(6, pkg, "instance", sig(nil, p, p, false))
	instance := *instanceRoot
	instance.typ = sig(nil, q, p, false)
	instance.origin = instanceRoot
	recv := NewVar(7, pkg, "receiver", NewPointer(i))
	method := NewFunc(8, pkg, "method", sig(recv, p, i, false))
	method.hasPtrRecv_, method.nointerface = true, true
	variadic := NewFunc(9, pkg, "variadic", sig(nil, NewSlice(p), q, true))
	baseline := NewFunc(10, pkg, "baseline", sig(nil, i, s, false))
	invalid := NewFunc(11, pkg, "invalid", nil)
	cases := []struct {
		source    *Func
		mapping   substMap
		expected  Type
		freshType bool
	}{
		{original, nil, original.typ, false},
		{original, substMap{p: p}, original.typ, false},
		{original, substMap{p: nil}, original.typ, false},
		{original, paired, sig(nil, q, s, false), true},
		{original, substMap{p: i}, sig(nil, i, q, false), true},
		{original, substMap{q: i}, sig(nil, p, i, false), true},
		{&instance, nil, instance.typ, false},
		{&instance, paired, sig(nil, s, q, false), true},
		{&instance, substMap{q: p}, sig(nil, p, p, false), true},
		{method, nil, method.typ, false},
		{method, paired, sig(recv, q, i, false), true},
		{variadic, nil, variadic.typ, false},
		{variadic, paired, sig(nil, NewSlice(q), s, true), true},
		{baseline, nil, baseline.typ, false},
		{baseline, paired, baseline.typ, false},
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
	originID := func(v *Func) int {
		if v == nil {
			return 0
		}
		return id(v)
	}
	flag := func(value bool) int {
		if value {
			return 1
		}
		return 0
	}
	metadata := func(v *Func) []int {
		return []int{id(v.parent), int(v.pos), id(v.pkg), id(v.name), int(v.order_), int(v.scopePos_),
			flag(v.hasPtrRecv_), flag(v.nointerface)}
	}
	for index, c := range cases {
		subst := subster{smap: c.mapping, ctxt: NewContext()}
		before := *c.source
		got := subst.func_(c.source)
		if got == nil || *c.source != before {
			t.Fatalf("fixture %d: nil result or mutated source", index)
		}
		if (got != c.source) != c.freshType {
			t.Fatalf("fixture %d: wrong Func identity", index)
		}
		expected := before
		if c.freshType {
			if got == c.source.origin {
				t.Fatalf("fixture %d: aliased stored origin", index)
			}
			expected.origin = c.source
			if before.origin != nil {
				expected.origin = before.origin
			}
			expectedSig := c.expected.(*Signature)
			actualSig, ok := got.typ.(*Signature)
			if !ok || !Identical(actualSig, expectedSig) || actualSig == expectedSig || actualSig == before.typ ||
				actualSig.Recv() != expectedSig.Recv() {
				t.Fatalf("fixture %d: wrong recreated signature or receiver", index)
			}
			expected.typ = actualSig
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
		observedType := id(got.typ)
		if c.freshType {
			storage = "new"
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
		if got := subst.func_(nil); got != nil {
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
			subst.func_(invalid)
		}()
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
