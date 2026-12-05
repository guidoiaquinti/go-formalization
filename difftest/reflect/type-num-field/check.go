package main

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type Leaf struct {
	A int
	B string
	C bool
}
type Outer struct {
	*Leaf
	X      string `json:"x"`
	hidden int
}
type Ring struct {
	*Ring
	Value int
}
type Number int
type 形 int
type Generic[T any] struct {
	Value T
	_     int
}

func observe(t reflect.Type) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = "!" + fmt.Sprint(caught)
		}
	}()
	return strconv.Itoa(t.NumField())
}

func run() error {
	var input strings.Builder
	var rows []string
	for _, typ := range []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[形](), reflect.TypeFor[bool](),
		reflect.TypeFor[complex128](), reflect.TypeFor[string](), reflect.TypeFor[[5]Leaf](),
		reflect.TypeFor[[]Leaf](), reflect.TypeFor[map[int]Leaf](), reflect.TypeFor[chan<- Leaf](),
		reflect.TypeFor[*Outer](), reflect.TypeFor[func(int) bool](), reflect.TypeFor[any](),
		reflect.TypeFor[interface{ String() string }](),
	} {
		got, want := observe(typ), "!reflect: NumField of non-struct type "+typ.String()
		if got != want {
			return fmt.Errorf("NumField(%v): got %q, want %q", typ, got, want)
		}
		input.WriteByte('0')
		for _, point := range typ.String() {
			fmt.Fprintf(&input, " %d", point)
		}
		input.WriteByte('\n')
		rows = append(rows, got)
	}
	add := func(typ reflect.Type, exactCount int) error {
		got, want := observe(typ), strconv.Itoa(exactCount)
		if got != want {
			return fmt.Errorf("NumField(%v): got %q, want %q", typ, got, want)
		}
		input.WriteByte('1')
		for i := range exactCount {
			field := typ.Field(i)
			token := 0
			if field.Anonymous {
				token = 1
				inner := field.Type
				if inner.Kind() == reflect.Pointer {
					inner = inner.Elem()
				}
				if inner.Kind() == reflect.Struct {
					token += inner.NumField()
				}
			}
			fmt.Fprintf(&input, " %d", token)
		}
		input.WriteByte('\n')
		rows = append(rows, got)
		return nil
	}
	for _, fixture := range []struct {
		typ   reflect.Type
		count int
	}{
		{reflect.TypeFor[struct{}](), 0}, {reflect.TypeFor[Leaf](), 3},
		{reflect.TypeFor[Outer](), 3}, {reflect.TypeFor[Ring](), 2},
		{reflect.TypeFor[Generic[Leaf]](), 2},
		{reflect.TypeFor[struct {
			Leaf
			Number
			_ bool
			_ int
		}](), 4},
		{reflect.TypeFor[struct {
			Nested Outer
			Values [3]Leaf
		}](), 2},
	} {
		if err := add(fixture.typ, fixture.count); err != nil {
			return err
		}
	}
	var counts []int
	for n := range 65 {
		counts = append(counts, n)
	}
	counts = append(counts, 65, 127, 128, 255, 256, 257, 511, 512, 1024)
	for _, count := range counts {
		fields := make([]reflect.StructField, count)
		for i := range fields {
			fields[i] = reflect.StructField{Name: fmt.Sprintf("F%d", i), Type: reflect.TypeFor[int]()}
		}
		if err := add(reflect.StructOf(fields), count); err != nil {
			return err
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-type-num-field", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.NumField profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
