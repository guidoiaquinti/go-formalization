package main

import (
	"fmt"
	"log"
	"math"
	"reflect"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type 名前 int
type Other int
type NamedOut func(float64, ...byte) (名前, Other)
type GenericOut[T any] func(T, ...T) (T, bool)
type Receiver struct{}

func (Receiver) Method(_ int, _ ...string) (名前, Other) { return 0, 0 }

func observe(t reflect.Type, i int) (out reflect.Type, raised any) {
	defer func() { raised = recover() }()
	return t.Out(i), nil
}

func run() error {
	var input strings.Builder
	var rows []string
	ids := make(map[reflect.Type]int)
	identity := func(t reflect.Type) int {
		if id, ok := ids[t]; ok {
			return id
		}
		id := len(ids) + 1
		ids[t] = id
		return id
	}
	addFunction := func(typ reflect.Type, results []reflect.Type) error {
		indexes := []int{math.MinInt, -1, len(results), len(results) + 1, math.MaxInt}
		for i := range results {
			indexes = append(indexes, i)
		}
		for _, index := range indexes {
			got, raised := observe(typ, index)
			if index < 0 || index >= len(results) {
				want := fmt.Sprintf("runtime error: index out of range [%d]", index)
				if index >= 0 {
					want += fmt.Sprintf(" with length %d", len(results))
				}
				runtimeErr, ok := raised.(runtime.Error)
				if !ok || runtimeErr.Error() != want {
					return fmt.Errorf("%v.Out(%d): panic %T %v, want runtime.Error %q", typ, index, raised, raised, want)
				}
				rows = append(rows, "!"+runtimeErr.Error())
			} else {
				want := results[index]
				if raised != nil || got != want {
					return fmt.Errorf("%v.Out(%d): type %v and panic %v, want type %v", typ, index, got, raised, want)
				}
				rows = append(rows, strconv.Itoa(identity(got)))
			}
			fmt.Fprintf(&input, "1 %d", index)
			for _, typ := range results {
				fmt.Fprintf(&input, " %d", identity(typ))
			}
			input.WriteByte('\n')
		}
		return nil
	}
	left, right, boolean := reflect.TypeFor[名前](), reflect.TypeFor[Other](), reflect.TypeFor[bool]()
	for _, witness := range []struct {
		typ     reflect.Type
		results []reflect.Type
	}{
		{reflect.TypeFor[func()](), nil},
		{reflect.TypeFor[func() 名前](), []reflect.Type{left}},
		{reflect.TypeFor[func([]int) Other](), []reflect.Type{right}},
		{reflect.TypeFor[NamedOut](), []reflect.Type{left, right}},
		{reflect.TypeFor[GenericOut[Other]](), []reflect.Type{right, boolean}},
		{reflect.TypeOf(Receiver{}.Method), []reflect.Type{left, right}},
		{reflect.TypeOf(Receiver.Method), []reflect.Type{left, right}},
	} {
		if err := addFunction(witness.typ, witness.results); err != nil {
			return err
		}
	}
	elements := []reflect.Type{
		reflect.TypeFor[int](), left, right, boolean, reflect.TypeFor[[]byte](), reflect.TypeFor[*Receiver](),
	}
	for _, in := range []int{0, 1, 2, 7} {
		for _, out := range []int{0, 1, 2, 7, 16, 63, 64, 127, 128} {
			if in+out > 128 {
				continue
			}
			args := make([]reflect.Type, in)
			for i := range args {
				args[i] = elements[(i+2)%len(elements)]
			}
			if in > 0 {
				args[in-1] = reflect.TypeFor[[]string]()
			}
			results := make([]reflect.Type, out)
			for i := range results {
				results[i] = elements[i%len(elements)]
			}
			if err := addFunction(reflect.FuncOf(args, results, false), results); err != nil {
				return err
			}
			if in > 0 {
				if err := addFunction(reflect.FuncOf(args, results, true), results); err != nil {
					return err
				}
			}
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[complex128](),
		reflect.TypeFor[名前](), reflect.TypeFor[Receiver](), reflect.TypeFor[*NamedOut](),
		reflect.TypeFor[[1]NamedOut](), reflect.TypeFor[[]NamedOut](), reflect.TypeFor[map[int]NamedOut](),
		reflect.TypeFor[chan NamedOut](), reflect.TypeFor[any](),
		reflect.TypeFor[interface{ Probe() NamedOut }](),
	} {
		want := "reflect: Out of non-func type " + typ.String()
		for _, index := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
			_, raised := observe(typ, index)
			if msg, ok := raised.(string); !ok || msg != want {
				return fmt.Errorf("%v.Out(%d): panic %T %v, want string %q", typ, index, raised, raised, want)
			}
			fmt.Fprintf(&input, "0 %d", index)
			for _, point := range typ.String() {
				fmt.Fprintf(&input, " %d", point)
			}
			input.WriteByte('\n')
			rows = append(rows, "!"+want)
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-type-out", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.Out profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
