package main

import (
	"fmt"
	"iter"
	"log"
	"reflect"
	"slices"
)

type inputNumber int
type callback func(inputNumber, ...inputNumber)

type factory func(reflect.Type) iter.Seq[reflect.Type]

type result struct {
	walks        [3][]reflect.Type
	stage, panic string
}

func observe(makeSequence factory, typ reflect.Type, budgets [3]int) (out result) {
	stage := "creation"
	defer func() {
		if raised := recover(); raised != nil {
			out.stage = stage
			if message, ok := raised.(string); ok {
				out.panic = message
			} else {
				out.panic = fmt.Sprintf("unexpected panic type %T", raised)
			}
		}
	}()
	sequence := makeSequence(typ)
	for i, budget := range budgets {
		stage = fmt.Sprintf("traversal %d", i+1)
		sequence(func(input reflect.Type) bool {
			out.walks[i] = append(out.walks[i], input)
			return len(out.walks[i]) <= budget
		})
	}
	return out
}

func stopAfterTwoTraversals(t reflect.Type) iter.Seq[reflect.Type] {
	sequence := t.Ins()
	calls := 0
	return func(yield func(reflect.Type) bool) {
		calls++
		if calls <= 2 {
			sequence(yield)
		}
	}
}

func sharedCursor(t reflect.Type) iter.Seq[reflect.Type] {
	if t.Kind() != reflect.Func {
		return t.Ins()
	}
	next := 0
	return func(yield func(reflect.Type) bool) {
		for next < t.NumIn() {
			input := t.In(next)
			next++
			if !yield(input) {
				return
			}
		}
	}
}

func yieldAgain(t reflect.Type) iter.Seq[reflect.Type] {
	if t.Kind() != reflect.Func {
		return t.Ins()
	}
	return func(yield func(reflect.Type) bool) {
		for i := range t.NumIn() {
			if !yield(t.In(i)) {
				if i+1 < t.NumIn() {
					yield(t.In(i + 1))
				}
				return
			}
		}
	}
}

func skipLast(t reflect.Type) iter.Seq[reflect.Type] {
	if t.Kind() != reflect.Func {
		return t.Ins()
	}
	return func(yield func(reflect.Type) bool) {
		for i := range t.NumIn() - 1 {
			if !yield(t.In(i)) {
				return
			}
		}
	}
}

func deferPanic(t reflect.Type) iter.Seq[reflect.Type] {
	return func(yield func(reflect.Type) bool) {
		t.Ins()(yield)
	}
}

func kindDiagnostic(t reflect.Type) iter.Seq[reflect.Type] {
	if t.Kind() != reflect.Func {
		panic("reflect: Ins of non-func type " + t.Kind().String())
	}
	return t.Ins()
}

func main() {
	integer, name := reflect.TypeFor[int](), reflect.TypeFor[inputNumber]()
	text, boolean := reflect.TypeFor[string](), reflect.TypeFor[bool]()
	fixtures := []struct {
		typ     reflect.Type
		budgets [3]int
		want    result
	}{
		{reflect.TypeFor[func()](), [3]int{}, result{}},
		{reflect.TypeFor[func(int, inputNumber, bool, []byte)](), [3]int{0, 2, 1},
			result{walks: [3][]reflect.Type{{integer}, {integer, name, boolean}, {integer, name}}}},
		{reflect.TypeFor[func(int, string, bool)](), [3]int{4, 0, 1},
			result{walks: [3][]reflect.Type{{integer, text, boolean}, {integer}, {integer, text}}}},
		{reflect.TypeFor[callback](), [3]int{1, 1, 0},
			result{walks: [3][]reflect.Type{{name, reflect.TypeFor[[]inputNumber]()},
				{name, reflect.TypeFor[[]inputNumber]()}, {name}}}},
		{name, [3]int{},
			result{stage: "creation", panic: "reflect: Ins of non-func type main.inputNumber"}},
		{reflect.TypeFor[*callback](), [3]int{},
			result{stage: "creation", panic: "reflect: Ins of non-func type *main.callback"}},
	}
	for _, probe := range []struct {
		name string
		run  factory
		want int
	}{
		{"pinned method", reflect.Type.Ins, 0},
		{"keep a cursor between traversals", sharedCursor, 3},
		{"stop after two traversals", stopAfterTwoTraversals, 3},
		{"yield again after false", yieldAgain, 3},
		{"skip the final input", skipLast, 2},
		{"defer the panic", deferPanic, 2},
		{"report kind instead of type name", kindDiagnostic, 2},
	} {
		mismatches := 0
		for _, fixture := range fixtures {
			got := observe(probe.run, fixture.typ, fixture.budgets)
			want := fixture.want
			matches := got.stage == want.stage && got.panic == want.panic
			for i := range want.walks {
				matches = matches && slices.Equal(got.walks[i], want.walks[i])
			}
			if !matches {
				mismatches++
			}
		}
		if mismatches != probe.want {
			log.Fatalf("%s: %d mismatches, want %d", probe.name, mismatches, probe.want)
		}
		fmt.Printf("%s: %d mismatches\n", probe.name, mismatches)
	}
}
