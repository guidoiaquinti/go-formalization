package main

import (
	"fmt"
	"iter"
	"log"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type 名前 int
type Other int
type Signature[T any] func(T, ...*T) (T, *T)
type Receiver struct{}

func (Receiver) Method(_ 名前, _ ...Other) (Other, 名前) { return 0, 0 }

func construct(t reflect.Type) (sequence iter.Seq[reflect.Type], raised any) {
	defer func() { raised = recover() }()
	return t.Outs(), nil
}

func traverse(sequence iter.Seq[reflect.Type], decisions []bool, want []reflect.Type) error {
	index := 0
	var mismatch error
	sequence(func(output reflect.Type) bool {
		if index >= len(want) || output != want[index] {
			mismatch = fmt.Errorf("callback %d: unexpected output descriptor %v", index, output)
			return false
		}
		index++
		return index > len(decisions) || decisions[index-1]
	})
	if mismatch != nil {
		return mismatch
	}
	if index != len(want) {
		return fmt.Errorf("got %d callbacks, want %d", index, len(want))
	}
	return nil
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
	prefix := func(args []reflect.Type, decisions []bool) []reflect.Type {
		if stop := slices.Index(decisions, false); stop >= 0 {
			return args[:min(stop+1, len(args))]
		}
		return args
	}
	render := func(types []reflect.Type) string {
		values := make([]string, len(types))
		for i, typ := range types {
			values[i] = strconv.Itoa(identity(typ))
		}
		return strings.Join(values, ",")
	}
	checkTraversals := func(typ reflect.Type, args []reflect.Type, scripts [][]bool) error {
		sequence := typ.Outs()
		results := make([]string, len(scripts))
		fmt.Fprintf(&input, "1 %d", len(scripts))
		for i, decisions := range scripts {
			want := prefix(args, decisions)
			if err := traverse(sequence, decisions, want); err != nil {
				return fmt.Errorf("Outs(%v) traversal %d: %w", typ, i+1, err)
			}
			results[i] = render(want)
			fmt.Fprintf(&input, " %d", len(decisions))
			for _, keepGoing := range decisions {
				if keepGoing {
					input.WriteString(" 1")
				} else {
					input.WriteString(" 0")
				}
			}
		}
		for _, arg := range args {
			fmt.Fprintf(&input, " %d", identity(arg))
		}
		input.WriteByte('\n')
		rows = append(rows, "|"+strings.Join(results, "|"))
		return nil
	}
	add := func(typ reflect.Type, args []reflect.Type) error {
		scripts := [][]bool{nil, {false}, {true}, {true, false}, {true, true, false},
			{false, true, true}, {true, true, true, false}}
		for _, first := range scripts {
			for _, second := range scripts {
				if err := checkTraversals(typ, args, [][]bool{first, second}); err != nil {
					return err
				}
			}
		}
		for _, repeated := range [][][]bool{
			{{false}, {true, false}, nil},
			{nil, {false, true, true}, {true, false}, {false}, nil},
			{{true}, {true, true, false}, nil, {true, true, true, false}, nil, {false}, nil},
		} {
			if err := checkTraversals(typ, args, repeated); err != nil {
				return err
			}
		}
		return nil
	}

	intType := reflect.TypeFor[int]()
	nameType := reflect.TypeFor[名前]()
	otherType := reflect.TypeFor[Other]()
	for _, witness := range []struct {
		typ     reflect.Type
		outputs []reflect.Type
	}{
		{reflect.TypeFor[func()](), nil},
		{reflect.TypeFor[func(int)](), nil},
		{reflect.TypeFor[func() int](), []reflect.Type{intType}},
		{reflect.TypeFor[func(名前, ...int) (Other, 名前)](), []reflect.Type{otherType, nameType}},
		{reflect.TypeFor[Signature[名前]](), []reflect.Type{nameType, reflect.TypeFor[*名前]()}},
		{reflect.TypeOf(Receiver{}.Method), []reflect.Type{otherType, nameType}},
		{reflect.TypeOf(Receiver.Method), []reflect.Type{otherType, nameType}},
	} {
		if err := add(witness.typ, witness.outputs); err != nil {
			return err
		}
	}
	types := []reflect.Type{intType, nameType, otherType, reflect.TypeFor[[]*名前]()}
	for _, size := range []int{0, 1, 2, 7, 16, 63, 128} {
		outputs := make([]reflect.Type, size)
		for i := range outputs {
			outputs[i] = types[i%len(types)]
		}
		for _, args := range [][]reflect.Type{nil, {reflect.TypeFor[bool](), reflect.TypeFor[[]byte]()}} {
			if len(args)+len(outputs) > 128 {
				continue
			}
			if err := add(reflect.FuncOf(args, outputs, false), outputs); err != nil {
				return err
			}
			if len(args) > 0 {
				if err := add(reflect.FuncOf(args, outputs, true), outputs); err != nil {
					return err
				}
			}
		}
	}

	for _, typ := range []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[名前](), reflect.TypeFor[[]func(int)](),
		reflect.TypeFor[*func(int)](), reflect.TypeFor[interface{ Call(int) }](),
		reflect.TypeFor[struct{ Func func(int) }](),
	} {
		message := "reflect: Outs of non-func type " + typ.String()
		if seq, caught := construct(typ); seq != nil || caught != message {
			return fmt.Errorf("Outs(%v): iterator present %t, panic %v, want %q", typ, seq != nil, caught, message)
		}
		input.WriteByte('0')
		for _, point := range typ.String() {
			fmt.Fprintf(&input, " %d", point)
		}
		input.WriteByte('\n')
		rows = append(rows, "!"+message)
	}
	for i, got := range check.LeanRows("godiff-reflect-type-outs", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.Outs profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
