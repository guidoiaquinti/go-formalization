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
type Signature[T any] func(T, ...*T) bool
type Receiver struct{}

func (Receiver) Method(_ 名前, _ ...Other) {}

func observe(typ reflect.Type, index int) (out reflect.Type, caught any) {
	defer func() { caught = recover() }()
	return typ.In(index), nil
}

func run() error {
	var input strings.Builder
	var wants []string
	ids := make(map[reflect.Type]int)
	identity := func(t reflect.Type) int {
		if id, exists := ids[t]; exists {
			return id
		}
		id := len(ids) + 1
		ids[t] = id
		return id
	}
	add := func(typ reflect.Type, args []reflect.Type) error {
		indices := make([]int, 0, len(args)+4)
		for index := range args {
			indices = append(indices, index)
		}
		indices = append(indices, math.MinInt, -1, len(args), math.MaxInt)
		for _, index := range indices {
			got, panicValue := observe(typ, index)
			var want string
			if 0 <= index && index < len(args) {
				if panicValue != nil || got != args[index] {
					return fmt.Errorf("In(%v, %d) = %v, panic %v, want exact type %v", typ, index, got, panicValue, args[index])
				}
				want = strconv.Itoa(identity(args[index]))
			} else {
				message := fmt.Sprintf("runtime error: index out of range [%d]", index)
				if index >= 0 {
					message += fmt.Sprintf(" with length %d", len(args))
				}
				value, ok := panicValue.(runtime.Error)
				if got != nil || !ok || value.Error() != message {
					return fmt.Errorf("In(%v, %d) = %v, panic %v, want %q", typ, index, got, panicValue, message)
				}
				want = "!" + message
			}
			fmt.Fprintf(&input, "1 %d", index)
			for _, arg := range args {
				fmt.Fprintf(&input, " %d", identity(arg))
			}
			input.WriteByte('\n')
			wants = append(wants, want)
		}
		return nil
	}

	intType := reflect.TypeFor[int]()
	nameType := reflect.TypeFor[名前]()
	otherType := reflect.TypeFor[Other]()
	namePointerSlice := reflect.TypeFor[[]*名前]()
	for _, witness := range []struct {
		typ  reflect.Type
		args []reflect.Type
	}{
		{reflect.TypeFor[func()](), nil},
		{reflect.TypeFor[func(int)](), []reflect.Type{intType}},
		{reflect.TypeFor[func(名前, Other) int](), []reflect.Type{nameType, otherType}},
		{reflect.TypeFor[func(...int)](), []reflect.Type{reflect.TypeFor[[]int]()}},
		{reflect.TypeFor[Signature[名前]](), []reflect.Type{nameType, namePointerSlice}},
		{reflect.TypeOf(Receiver{}.Method), []reflect.Type{nameType, reflect.TypeFor[[]Other]()}},
		{reflect.TypeOf(Receiver.Method), []reflect.Type{reflect.TypeFor[Receiver](), nameType, reflect.TypeFor[[]Other]()}},
	} {
		if err := add(witness.typ, witness.args); err != nil {
			return err
		}
	}
	types := []reflect.Type{intType, nameType, otherType, namePointerSlice}
	for _, size := range []int{0, 1, 2, 7, 16, 63, 128} {
		args := make([]reflect.Type, size)
		for i := range args {
			args[i] = types[i%len(types)]
		}
		if size > 0 {
			args[size-1] = namePointerSlice
		}
		for _, outputs := range [][]reflect.Type{nil, {reflect.TypeFor[bool](), intType}} {
			if len(args)+len(outputs) > 128 {
				continue
			}
			if err := add(reflect.FuncOf(args, outputs, false), args); err != nil {
				return err
			}
			if size > 0 {
				if err := add(reflect.FuncOf(args, outputs, true), args); err != nil {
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
		message := "reflect: In of non-func type " + typ.String()
		for _, index := range []int{-1, 0, math.MaxInt} {
			if got, caught := observe(typ, index); got != nil || caught != message {
				return fmt.Errorf("In(%v, %d) = %v, panic %v, want %q", typ, index, got, caught, message)
			}
			fmt.Fprintf(&input, "0 %d", index)
			for _, point := range typ.String() {
				fmt.Fprintf(&input, " %d", point)
			}
			input.WriteByte('\n')
			wants = append(wants, "!"+message)
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-type-in", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.In profiles.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
