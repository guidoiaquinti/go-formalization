package types

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesSubsterTyp(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_SUBSTER_TYP"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	bound := NewInterfaceType(nil, nil).Complete()
	p := NewTypeParam(NewTypeName(1, nil, "P", nil), bound)
	q := NewTypeParam(NewTypeName(2, nil, "Q", nil), bound)
	params := map[*TypeParam]int{p: 0, q: 1}
	var encode func(Type) []int
	encode = func(typ Type) []int {
		switch v := typ.(type) {
		case nil:
			return []int{0}
		case *Basic:
			return []int{1, int(v.Kind())}
		case *TypeParam:
			return []int{2, params[v]}
		case *Array:
			return append([]int{3, int(v.Len())}, encode(v.Elem())...)
		case *Slice:
			return append([]int{4}, encode(v.Elem())...)
		case *Pointer:
			return append([]int{5}, encode(v.Elem())...)
		case *Map:
			return append(append([]int{6}, encode(v.Key())...), encode(v.Elem())...)
		case *Chan:
			return append([]int{7, int(v.Dir())}, encode(v.Elem())...)
		default:
			t.Fatalf("unexpected type %T", typ)
			return nil
		}
	}
	type witness struct {
		input, expected Type
		panicExpected   bool
		validate        func(Type) bool
	}
	direct := func(input, output Type) witness {
		return witness{input, output, false, func(actual Type) bool { return actual == output }}
	}
	holes := witness{nil, nil, true, nil}
	unary := func(w witness, acceptsNil bool, wrap func(Type) Type, inspect func(Type) Type) witness {
		input := wrap(w.input)
		if acceptsNil && w.input == nil {
			w = direct(nil, Typ[Invalid])
		}
		if w.panicExpected {
			return witness{input: input, panicExpected: true}
		}
		if w.input == w.expected {
			return direct(input, input)
		}
		expected := wrap(w.expected)
		return witness{input, expected, false, func(actual Type) bool {
			return actual != input && actual != expected && w.validate(inspect(actual))
		}}
	}
	pair := func(key, elem witness) witness {
		input := NewMap(key.input, elem.input)
		if key.panicExpected || elem.panicExpected {
			return witness{input: input, panicExpected: true}
		}
		if key.input == key.expected && elem.input == elem.expected {
			return direct(input, input)
		}
		expected := NewMap(key.expected, elem.expected)
		return witness{input, expected, false, func(actual Type) bool {
			typed, ok := actual.(*Map)
			return ok && typed != input && typed != expected && key.validate(typed.Key()) && elem.validate(typed.Elem())
		}}
	}
	ptr := func(w witness) witness {
		return unary(w, false, func(t Type) Type { return NewPointer(t) }, func(t Type) Type { return t.(*Pointer).Elem() })
	}
	slice := func(w witness) witness {
		return unary(w, true, func(t Type) Type { return NewSlice(t) }, func(t Type) Type { return t.(*Slice).Elem() })
	}
	arr := func(w witness, length int64) witness {
		return unary(w, true, func(t Type) Type { return NewArray(t, length) }, func(t Type) Type { return t.(*Array).Elem() })
	}
	channel := func(w witness, dir ChanDir) witness {
		return unary(w, false, func(t Type) Type { return NewChan(dir, t) }, func(t Type) Type { return t.(*Chan).Elem() })
	}
	integer, text := Typ[Int], Typ[String]
	sliceBinding := NewSlice(q)
	configurations := []struct {
		mapping          substMap
		pResult, qResult Type
	}{
		{nil, p, q},
		{substMap{p: nil, q: nil}, p, q},
		{substMap{p: p, q: q}, p, q},
		{substMap{p: integer}, integer, q},
		{substMap{q: text}, p, text},
		{substMap{p: q, q: text}, q, text},
		{substMap{p: q, q: p}, q, p},
		{substMap{p: sliceBinding, q: integer}, sliceBinding, integer},
	}
	for _, cfg := range configurations {
		var mapping []int
		count := 0
		for _, param := range []*TypeParam{p, q} {
			arg := cfg.mapping[param]
			if arg == nil {
				continue
			}
			count++
			mapping = append(mapping, params[param])
			mapping = append(mapping, encode(arg)...)
		}
		subst := subster{smap: cfg.mapping, ctxt: NewContext()}
		add := func(w witness) {
			t.Helper()
			var got Type
			var raised any
			func() {
				defer func() { raised = recover() }()
				got = subst.typ(w.input)
			}()
			fmt.Fprint(rows, count)
			for _, token := range mapping {
				fmt.Fprintf(rows, " %d", token)
			}
			for _, token := range encode(w.input) {
				fmt.Fprintf(rows, " %d", token)
			}
			if w.panicExpected {
				if raised != "nil typ" {
					t.Fatalf("expected nil-type panic, got %T %v", raised, raised)
				}
				fmt.Fprintln(rows, "|nil typ")
				return
			}
			if raised != nil || !Identical(got, w.expected) || !w.validate(got) {
				t.Fatalf("input %v: got %v, panic %v, expected %v with prescribed leaf/root identities", w.input, got, raised, w.expected)
			}
			parts := make([]string, 0)
			for _, token := range encode(got) {
				parts = append(parts, strconv.Itoa(token))
			}
			fmt.Fprintf(rows, "|%t:%s\n", got != w.input, strings.Join(parts, ","))
		}
		strands := []witness{holes, direct(integer, integer), direct(Typ[Invalid], Typ[Invalid]),
			direct(text, text), direct(p, cfg.pResult), direct(q, cfg.qResult)}
		keys := []witness{holes, direct(integer, integer), ptr(strands[4]), ptr(strands[5])}
		for _, w := range strands {
			for _, form := range []witness{w, slice(w), ptr(w), arr(w, 0), arr(w, 3), channel(w, SendRecv),
				channel(w, SendOnly), channel(w, RecvOnly), ptr(slice(w)), slice(ptr(w)), arr(channel(w, RecvOnly), 2)} {
				add(form)
			}
			for _, key := range keys {
				add(pair(key, w))
				add(ptr(pair(key, slice(w))))
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
