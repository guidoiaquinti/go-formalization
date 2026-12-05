package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type keyStruct struct{ ID int }
type namedValue int
type namedMap map[keyStruct]namedValue

type entry struct{ key, value int }

type fixture struct {
	first, second []entry
	style         int
}

var panics = map[string]string{
	"MapIter.Key called before Next":                                                "e1",
	"MapIter.Value called before Next":                                              "e1",
	"MapIter.Key called on exhausted iterator":                                      "e2",
	"MapIter.Value called on exhausted iterator":                                    "e2",
	"MapIter.Next called on an iterator that does not have an associated map Value": "e5",
	"MapIter.Next called on exhausted iterator":                                     "e6",
}

func observe(call func() string) (result string) {
	defer func() {
		if p := recover(); p != nil {
			if e, ok := p.(*reflect.ValueError); ok && e.Kind == reflect.Int {
				result = "e7"
				return
			}
			result = panics[fmt.Sprint(p)]
			if result == "" {
				panic(p)
			}
		}
	}()
	return call()
}

func peek(it *reflect.MapIter) string {
	readKey := observe(func() string { return fmt.Sprint(it.Key().Interface()) })
	readValue := observe(func() string { return fmt.Sprint(it.Value().Interface()) })
	return readKey + "," + readValue
}

func observeNext(it *reflect.MapIter) string {
	return observe(func() string {
		if it.Next() {
			return "1"
		}
		return "0"
	})
}

func mapValue(entries []entry, style int) reflect.Value {
	if style == 0 {
		var m map[int]string
		if entries != nil {
			m = make(map[int]string, len(entries))
			for _, e := range entries {
				m[e.key] = strconv.Itoa(e.value)
			}
		}
		return reflect.ValueOf(m)
	}
	var m namedMap
	if entries != nil {
		m = make(namedMap, len(entries))
		for _, e := range entries {
			m[keyStruct{e.key}] = namedValue(e.value)
		}
	}
	return reflect.ValueOf(m)
}

func entryValue(m reflect.Value, k, v reflect.Value) entry {
	if k.Type() != m.Type().Key() || v.Type() != m.Type().Elem() || k.CanAddr() || v.CanAddr() {
		panic("unexpected key/value type or addressability")
	}
	if !reflect.DeepEqual(v.Interface(), m.MapIndex(k).Interface()) {
		panic("iterator did not preserve the key/value association")
	}
	switch k := k.Interface().(type) {
	case int:
		n, err := strconv.Atoi(v.String())
		if err != nil {
			panic(err)
		}
		return entry{k, n}
	case keyStruct:
		return entry{k.ID, int(v.Int())}
	default:
		panic("unexpected key type")
	}
}

func cycle(it *reflect.MapIter, m reflect.Value) string {
	it.Reset(m)
	before := peek(it)
	rows := make([]entry, 0, m.Len())
	for it.Next() {
		k, v := it.Key(), it.Value()
		rows = append(rows, entryValue(m, k, v))
		if len(rows) == 1 {
			rejected := observe(func() string {
				it.Reset(reflect.ValueOf(42))
				return "ok"
			})
			if rejected != "e7" || entryValue(m, it.Key(), it.Value()) != rows[0] {
				panic("invalid Reset changed the current entry")
			}
		}
	}
	slices.SortFunc(rows, func(a, b entry) int { return a.key - b.key })
	parts := make([]string, len(rows))
	for i, row := range rows {
		parts[i] = fmt.Sprintf("%d:%d", row.key, row.value)
	}
	return before + "[" + strings.Join(parts, ",") + "]" + peek(it) + "," + observeNext(it)
}

func result(f fixture) string {
	var it reflect.MapIter
	initial := peek(&it) + "," + observeNext(&it)
	a, b := mapValue(f.first, f.style), mapValue(f.second, 1-f.style)
	first, second, third := cycle(&it, a), cycle(&it, a), cycle(&it, b)
	wrong := observe(func() string {
		it.Reset(reflect.ValueOf(42))
		return "ok"
	}) + "," + peek(&it)
	it.Reset(reflect.Value{})
	clear := peek(&it) + "," + observeNext(&it)
	return strings.Join([]string{initial, first, second, third, wrong, clear}, " ")
}

func run() error {
	sets := [][]entry{nil, {}, {{0, 0}}, {{0, 3}, {1, 0}}, {{1, 5}, {2, 5}, {9, 0}}}
	var fixtures []fixture
	for _, a := range sets {
		for _, b := range sets {
			for style := range 2 {
				fixtures = append(fixtures, fixture{a, b, style})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		entries := func() []entry {
			if random.IntN(10) == 0 {
				return nil
			}
			list := make([]entry, random.IntN(9))
			for i := range list {
				list[i] = entry{i*3 + random.IntN(3), random.IntN(21)}
			}
			return list
		}
		for range 20000 {
			fixtures = append(fixtures, fixture{entries(), entries(), random.IntN(2)})
		}
	}
	var input strings.Builder
	for _, f := range fixtures {
		fmt.Fprint(&input, len(f.first))
		for _, entries := range [][]entry{f.first, f.second} {
			for _, e := range entries {
				fmt.Fprintf(&input, " %d %d", e.key, e.value)
			}
		}
		fmt.Fprintln(&input)
	}
	for i, got := range check.LeanRows("godiff-reflect-map-iter", len(fixtures), strings.NewReader(input.String())) {
		f := fixtures[i]
		if want := result(f); got != want {
			return fmt.Errorf("fixture %+v: Lean %q, Go %q", f, got, want)
		}
	}
	fmt.Printf("%d deterministic reflection map fixtures matched across four declarations\n", len(fixtures))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
