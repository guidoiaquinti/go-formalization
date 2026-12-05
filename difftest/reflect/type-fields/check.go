package main

import (
	"fmt"
	"iter"
	"log"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type Leaf struct {
	Inside int
}
type Outer struct {
	*Leaf
	Text   string `json:"text"`
	hidden int
}
type 名前 struct {
	元 [3]byte
	Leaf
}
type Other struct {
	Inside string
}
type Layered struct {
	Leaf
	Other
	Inside bool
}

func eagerTypeFields(t reflect.Type) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = "!" + fmt.Sprint(caught)
		}
	}()
	_ = t.Fields()
	return "returned"
}

func visit(t reflect.Type, sequence iter.Seq[reflect.StructField], budget int) (string, error) {
	var rendered []string
	var checkErr error
	sequence(func(field reflect.StructField) bool {
		index := len(rendered)
		if index >= t.NumField() || !reflect.DeepEqual(field, t.Field(index)) {
			checkErr = fmt.Errorf("%v returned wrong metadata for direct field %d: %+v", t, index, field)
			return false
		}
		if len(field.Index) != 1 || field.Index[0] != index {
			checkErr = fmt.Errorf("%v returned unexpected path %v at index %d", t, field.Index, index)
			return false
		}
		rendered = append(rendered, strconv.Itoa(2*index+1))
		return len(rendered) <= budget
	})
	if checkErr != nil {
		return "", checkErr
	}
	if len(rendered) != min(t.NumField(), budget+1) {
		return "", fmt.Errorf("%v budget %d yielded %d direct fields", t, budget, len(rendered))
	}
	return strings.Join(rendered, ","), nil
}

func run() error {
	var input strings.Builder
	var rows []string
	for _, typ := range []reflect.Type{reflect.TypeFor[int](), reflect.TypeFor[*Outer](), reflect.TypeFor[any]()} {
		want := "!reflect: Fields of non-struct type " + typ.String()
		if got := eagerTypeFields(typ); got != want {
			return fmt.Errorf("Fields(%v) returned %q, want %q", typ, got, want)
		}
		input.WriteByte('0')
		for _, point := range typ.String() {
			fmt.Fprintf(&input, " %d", point)
		}
		input.WriteByte('\n')
		rows = append(rows, want)
	}
	types := []reflect.Type{
		reflect.TypeFor[struct{}](), reflect.TypeFor[Leaf](), reflect.TypeFor[Outer](),
		reflect.TypeFor[名前](), reflect.TypeFor[Layered](),
		reflect.TypeFor[struct {
			Array [2]int
			Map   map[string]int
		}](),
		reflect.TypeFor[struct {
			Prefix bool
			Middle struct{ Nested int }
			End    string
		}](),
	}
	catalog := []reflect.StructField{
		{Name: "Integer", Type: reflect.TypeFor[int](), Tag: `reflect:"a"`},
		{Name: "Text", Type: reflect.TypeFor[string](), Tag: `reflect:"é"`},
		{Name: "Leaf", Type: reflect.TypeFor[*Leaf](), Anonymous: true},
		{Name: "Map", Type: reflect.TypeFor[map[int]string]()},
	}
	var generate func([]reflect.StructField, int)
	generate = func(fields []reflect.StructField, used int) {
		types = append(types, reflect.StructOf(fields))
		for i, field := range catalog {
			if used&(1<<i) == 0 {
				generate(append(fields, field), used|(1<<i))
			}
		}
	}
	generate(nil, 0)
	for _, typ := range types {
		for a := range 7 {
			for b := range 7 {
				sequence := typ.Fields()
				first, err := visit(typ, sequence, a)
				if err != nil {
					return err
				}
				second, err := visit(typ, sequence, b)
				if err != nil {
					return err
				}
				fmt.Fprintf(&input, "1 %d %d", a, b)
				for i := range typ.NumField() {
					fmt.Fprintf(&input, " %d", 2*i+1)
				}
				input.WriteByte('\n')
				rows = append(rows, "|"+first+"|"+second)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-type-fields", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.Fields profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
