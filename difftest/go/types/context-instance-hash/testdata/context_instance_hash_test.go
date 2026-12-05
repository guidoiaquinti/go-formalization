package types

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesContextInstanceHash(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CONTEXT_INSTANCE_HASH"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	pkg := NewPackage("probe/hash", "hashFixture")
	i, s := Typ[Int], Typ[String]
	named := NewNamed(NewTypeName(1, pkg, "N", nil), i, nil)
	named2 := NewNamed(NewTypeName(2, pkg, "M", nil), s, nil)
	bound := NewInterfaceType(nil, nil).Complete()
	p := NewTypeParam(NewTypeName(3, pkg, "P", nil), bound)
	generic := NewNamed(NewTypeName(4, pkg, "Box", nil), NewSlice(p), nil)
	generic.SetTypeParams([]*TypeParam{p})
	instantiated, err := Instantiate(nil, generic, []Type{i}, false)
	if err != nil {
		t.Fatal(err)
	}
	type part struct {
		text      string
		reference int
	}
	literal := func(text string) part { return part{text, -1} }
	ref := func(key int) part { return part{"", key} }
	type descriptor struct {
		typ   Type
		parts []part
	}
	docs := []descriptor{
		{i, []part{literal("int")}},
		{s, []part{literal("string")}},
		{named, []part{ref(2), literal("probe/hash.N")}},
		{named2, []part{ref(3), literal("probe/hash.M")}},
		{generic, []part{ref(4), literal("probe/hash.Box")}},
		{instantiated, []part{ref(5), literal("probe/hash.Box[int]")}},
		{NewMap(named, NewPointer(named2)), []part{literal("map["), ref(2), literal("probe/hash.N]*"), ref(3), literal("probe/hash.M")}},
		{NewChan(SendRecv, NewChan(RecvOnly, named)), []part{literal("chan (<-chan "), ref(2), literal("probe/hash.N)")}},
		{NewStruct([]*Var{NewField(5, pkg, "É", i, false)}, []string{`label:"has space"`}),
			[]part{literal(`struct{É int "label:\"has space\""}`)}},
		{NewSignatureType(nil, nil, nil, NewTuple(NewParam(6, pkg, "ignored", i)),
			NewTuple(NewParam(7, pkg, "alsoIgnored", s)), false), []part{literal("func(int) string")}},
		{NewAlias(NewTypeName(8, pkg, "Alias", nil), named), []part{literal("probe/hash.Alias"), ref(2), literal("probe/hash.N")}},
		{NewArray(NewSlice(named2), 0), []part{literal("[0][]"), ref(3), literal("probe/hash.M")}},
	}
	add := func(seed []int, context bool, origin int, args []int) {
		t.Helper()
		var ctx *Context
		flag := 0
		if context {
			ctx = NewContext()
			flag = 1
		}
		order := slices.Clone(seed)
		if !context && len(seed) != 0 {
			t.Fatal("nil context with seed")
		}
		for index, key := range seed {
			if got := ctx.getID(docs[key].typ); got != index {
				t.Fatalf("bad seed ID %d, want %d", got, index)
			}
		}
		intern := func(ref int) string {
			id := slices.Index(order, ref)
			if id < 0 {
				id = len(order)
				order = append(order, ref)
			}
			return strconv.Itoa(id)
		}
		render := func(parts []part) string {
			var result strings.Builder
			for _, piece := range parts {
				if piece.reference < 0 {
					result.WriteString(piece.text)
				} else {
					result.WriteString(intern(piece.reference))
				}
			}
			return result.String()
		}
		var originType Type
		if origin >= 0 {
			originType = docs[origin].typ
		}
		argTypes := make([]Type, len(args))
		for index, arg := range args {
			argTypes[index] = docs[arg].typ
		}
		var got string
		var raised any
		func() {
			defer func() { raised = recover() }()
			got = ctx.instanceHash(originType, argTypes)
		}()
		switch {
		case !context:
			msg, ok := raised.(string)
			if !ok || !strings.HasSuffix(msg, "/go/types/context.go:69: assertion failed") {
				t.Fatalf("nil context: got %T %v", raised, raised)
			}
			got = "!context"
		case origin < 0:
			msg, ok := raised.(string)
			if !ok || !strings.HasSuffix(msg, "/go/types/context.go:70: assertion failed") {
				t.Fatalf("nil origin: got %T %v", raised, raised)
			}
			got = "!origin"
		default:
			if raised != nil {
				t.Fatalf("unexpected panic %v", raised)
			}
			want := intern(origin) + render(docs[origin].parts)
			if len(args) > 0 {
				parts := make([]string, len(args))
				for j, key := range args {
					parts[j] = render(docs[key].parts)
				}
				want += "[" + strings.Join(parts, ",") + "]"
			}
			want = strings.Map(func(r rune) rune {
				if r == ' ' {
					return '#'
				}
				return r
			}, want)
			if got != want {
				t.Fatalf("seed %v origin %d args %v: hash %q, want %q", seed, origin, args, got, want)
			}
		}
		if ctx != nil && (ctx.nextID != len(order) || len(ctx.originIDs) != len(order)) {
			t.Fatalf("seed %v origin %d args %v: incorrect context state", seed, origin, args)
		}
		state := make([]string, len(docs))
		for index, d := range docs {
			want := slices.Index(order, index)
			state[index] = "-"
			if ctx == nil {
				continue
			}
			have, ok := ctx.originIDs[d.typ]
			if ok != (want >= 0) || ok && have != want {
				t.Fatalf("key %d: id %d (%t), want %d", index, have, ok, want)
			}
			if ok {
				state[index] = strconv.Itoa(have)
			}
		}
		writeParts := func(parts []part) {
			fmt.Fprintf(rows, " %d", len(parts))
			for _, piece := range parts {
				if piece.reference >= 0 {
					fmt.Fprintf(rows, " 1 %d", piece.reference)
					continue
				}
				points := []rune(piece.text)
				fmt.Fprintf(rows, " 0 %d", len(points))
				for _, point := range points {
					fmt.Fprintf(rows, " %d", point)
				}
			}
		}
		fmt.Fprintf(rows, "%d %d %d %d", flag, origin, len(docs), len(seed))
		for _, key := range seed {
			fmt.Fprintf(rows, " %d", key)
		}
		if origin < 0 {
			writeParts(nil)
		} else {
			writeParts(docs[origin].parts)
		}
		fmt.Fprintf(rows, " %d", len(args))
		for _, key := range args {
			writeParts(docs[key].parts)
		}
		fmt.Fprintf(rows, "|%s;%d:%s\n", got, len(order), strings.Join(state, ","))
	}
	for _, seed := range [][]int{nil, {0, 1}, {3, 2}, {7, 0, 9, 2}} {
		for origin := range docs {
			add(seed, true, origin, nil)
			for a := range docs {
				add(seed, true, origin, []int{a})
				for b := range docs {
					add(seed, true, origin, []int{a, b})
				}
			}
		}
	}
	add(nil, false, -1, nil)
	add(nil, false, 2, []int{3})
	add([]int{3, 2}, true, -1, []int{9})
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
