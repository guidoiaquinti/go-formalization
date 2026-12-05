package main

import (
	"fmt"
	"iter"
	"log"
	"reflect"
	"slices"
)

type element int
type namedText string
type sequence = iter.Seq2[reflect.Value, reflect.Value]
type constructor func(reflect.Value) sequence

const repeatPanic = "reflect: call of reflect.Value.Elem on array Value"

type observation struct {
	index       int
	value       int64
	kind        reflect.Type
	addressable bool
	settable    bool
	alias       bool
}

type fixture struct {
	name        string
	source      reflect.Value
	native      []element
	writable    bool
	text        string
	budget      int
	unsupported bool
}

func makeFixtures() []fixture {
	a := &[3]element{3, -4, 9}
	raw := "é\xffA"
	return []fixture{
		{name: "pointer early", source: reflect.ValueOf(a), native: a[:], writable: true},
		{name: "pointer full", source: reflect.ValueOf(a), native: a[:], writable: true, budget: 8},
		{name: "pointer empty", source: reflect.ValueOf(&[0]element{}), writable: true},
		{name: "array read-only", source: reflect.ValueOf(*a), native: a[:]},
		{name: "array writable", source: reflect.ValueOf(a).Elem(), native: a[:], writable: true, budget: 8},
		{name: "slice early", source: reflect.ValueOf(a[:]), native: a[:], writable: true},
		{name: "slice nil", source: reflect.ValueOf([]element(nil)), writable: true},
		{name: "named malformed string early", source: reflect.ValueOf(namedText(raw)), text: raw, budget: 1},
		{name: "builtin malformed string full", source: reflect.ValueOf(raw), text: raw, budget: 8},
		{name: "non-iterable int", source: reflect.ValueOf(1), unsupported: true},
		{name: "nil array pointer", source: reflect.ValueOf((*[3]element)(nil)), unsupported: true},
	}
}

func create(makeSeq constructor, source reflect.Value) (seq sequence, panicText string) {
	defer func() {
		if p := recover(); p != nil {
			panicText = fmt.Sprint(p)
		}
	}()
	return makeSeq(source), ""
}

func collect(seq sequence, f fixture) (events []observation, panicText string, keysOK bool) {
	keysOK = true
	defer func() {
		if p := recover(); p != nil {
			panicText = fmt.Sprint(p)
		}
	}()
	seq(func(index, value reflect.Value) bool {
		if index.Type() != reflect.TypeFor[int]() || index.CanAddr() || index.CanSet() {
			keysOK = false
			return false
		}
		i := int(index.Int())
		alias := false
		if i >= 0 && i < len(f.native) && value.CanAddr() {
			ref, ok := value.Addr().Interface().(*element)
			alias = ok && ref == &f.native[i]
		}
		events = append(events, observation{i, value.Int(), value.Type(), value.CanAddr(), value.CanSet(), alias})
		return len(events) <= f.budget
	})
	return
}

func checkFixture(makeSeq constructor, f fixture) bool {
	seq, panicText := create(makeSeq, f.source)
	if f.unsupported {
		return panicText == fmt.Sprintf("reflect: %v cannot produce iter.Seq2[Value, Value]", f.source.Type())
	}
	if panicText != "" || seq == nil {
		return false
	}
	var want []observation
	if f.source.Kind() == reflect.String {
		for i, r := range f.text {
			want = append(want, observation{i, int64(r), reflect.TypeFor[rune](), false, false, false})
		}
	} else {
		for i, v := range f.native {
			want = append(want, observation{i, int64(v), reflect.TypeFor[element](), f.writable, f.writable, f.writable})
		}
	}
	want = want[:min(len(want), f.budget+1)]
	events, panicText, keysOK := collect(seq, f)
	if !keysOK || panicText != "" || !slices.Equal(events, want) {
		return false
	}
	events, panicText, keysOK = collect(seq, f)
	if f.source.Kind() == reflect.Pointer {
		return keysOK && panicText == repeatPanic && len(events) == 0
	}
	return keysOK && panicText == "" && slices.Equal(events, want)
}

func resetPointer(source reflect.Value) sequence {
	seq := source.Seq2()
	if source.Kind() != reflect.Pointer {
		return seq
	}
	return func(yield func(reflect.Value, reflect.Value) bool) { source.Seq2()(yield) }
}

func ignoreStop(source reflect.Value) sequence {
	seq := source.Seq2()
	return func(yield func(reflect.Value, reflect.Value) bool) {
		seq(func(k, v reflect.Value) bool {
			yield(k, v)
			return true
		})
	}
}

func copyYieldedValue(source reflect.Value) sequence {
	seq := source.Seq2()
	return func(yield func(reflect.Value, reflect.Value) bool) {
		seq(func(k, v reflect.Value) bool {
			if v.CanAddr() {
				v = reflect.ValueOf(v.Interface())
			}
			return yield(k, v)
		})
	}
}

func ordinalStringKeys(source reflect.Value) sequence {
	seq := source.Seq2()
	if source.Kind() != reflect.String {
		return seq
	}
	return func(yield func(reflect.Value, reflect.Value) bool) {
		n := 0
		seq(func(_, value reflect.Value) bool {
			key := reflect.ValueOf(n)
			n++
			return yield(key, value)
		})
	}
}

func delayedValidation(source reflect.Value) sequence {
	if source.Kind() == reflect.Int || (source.Kind() == reflect.Pointer && source.IsNil()) {
		return func(yield func(reflect.Value, reflect.Value) bool) { source.Seq2()(yield) }
	}
	return source.Seq2()
}

func main() {
	fixtures := makeFixtures()
	for _, check := range []struct {
		name        string
		constructor constructor
		failures    int
	}{
		{"Go", reflect.Value.Seq2, 0},
		{"reset-pointer", resetPointer, 3},
		{"ignore-stop", ignoreStop, 4},
		{"copy-value", copyYieldedValue, 4},
		{"ordinal-string-keys", ordinalStringKeys, 2},
		{"delayed-validation", delayedValidation, 2},
	} {
		var bad []string
		for _, f := range fixtures {
			if !checkFixture(check.constructor, f) {
				bad = append(bad, f.name)
			}
		}
		if len(bad) != check.failures {
			log.Fatalf("%s: %d mismatches, want %d (%v)", check.name, len(bad), check.failures, bad)
		}
		fmt.Printf("%s: %d/%d mismatches %v\n", check.name, len(bad), len(fixtures), bad)
	}
}
