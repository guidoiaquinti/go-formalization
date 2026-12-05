package main

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type 名前 int
type Other int
type Record struct{ Next *Record }
type KeyOf[T comparable] struct{ Field T }
type GenericMap[K comparable, V any] map[K]V
type NamedMap map[名前]Other

func observe(t reflect.Type) (key reflect.Type, panicText string) {
	defer func() {
		if caught := recover(); caught != nil {
			panicText = "!" + fmt.Sprint(caught)
		}
	}()
	return t.Key(), ""
}

func run() error {
	var input strings.Builder
	var rows []string
	ids := make(map[reflect.Type]int)
	identity := func(t reflect.Type) int {
		if t == nil {
			return 0
		}
		if id, ok := ids[t]; ok {
			return id
		}
		id := len(ids) + 1
		ids[t] = id
		return id
	}
	add := func(typ, origin, element reflect.Type) error {
		want := strconv.Itoa(identity(origin))
		if origin == nil {
			want = "!reflect: Key of non-map type " + typ.String()
		}
		actual, panicText := observe(typ)
		if actual != origin {
			return fmt.Errorf("Key(%v): type identity %v, want %v", typ, actual, origin)
		}
		got := strconv.Itoa(identity(actual))
		if panicText != "" {
			got = panicText
		}
		if got != want {
			return fmt.Errorf("Key(%v): result %q, want %q", typ, got, want)
		}
		fmt.Fprintf(&input, "%d %d %d", typ.Kind(), identity(element), identity(origin))
		if origin == nil {
			for _, point := range typ.String() {
				fmt.Fprintf(&input, " %d", point)
			}
		}
		input.WriteByte('\n')
		rows = append(rows, got)
		return nil
	}
	for _, fixture := range []struct{ typ, key, element reflect.Type }{
		{reflect.TypeFor[NamedMap](), reflect.TypeFor[名前](), reflect.TypeFor[Other]()},
		{reflect.TypeFor[map[Other]名前](), reflect.TypeFor[Other](), reflect.TypeFor[名前]()},
		{reflect.TypeFor[map[any]any](), reflect.TypeFor[any](), reflect.TypeFor[any]()},
		{reflect.TypeFor[map[*Record]Record](), reflect.TypeFor[*Record](), reflect.TypeFor[Record]()},
		{reflect.TypeFor[GenericMap[KeyOf[名前], []Other]](), reflect.TypeFor[KeyOf[名前]](), reflect.TypeFor[[]Other]()},
		{reflect.TypeFor[map[chan<- int]<-chan int](), reflect.TypeFor[chan<- int](), reflect.TypeFor[<-chan int]()},
	} {
		if err := add(fixture.typ, fixture.key, fixture.element); err != nil {
			return err
		}
	}
	keys := []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[名前](), reflect.TypeFor[Other](),
		reflect.TypeFor[string](), reflect.TypeFor[[0]int](), reflect.TypeFor[[2]string](),
		reflect.TypeFor[*Record](), reflect.TypeFor[AnyKey](), reflect.TypeFor[<-chan int](),
		reflect.TypeFor[KeyOf[名前]](),
	}
	elements := []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[名前](), reflect.TypeFor[Other](),
		reflect.TypeFor[[]int](), reflect.TypeFor[map[string]int](), reflect.TypeFor[Record](),
		reflect.TypeFor[func()](), reflect.TypeFor[interface{ String() string }](),
	}
	for _, key := range keys {
		for _, element := range elements {
			if err := add(reflect.MapOf(key, element), key, element); err != nil {
				return err
			}
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[float64](),
		reflect.TypeFor[complex128](), reflect.TypeFor[string](), reflect.TypeFor[名前](),
		reflect.TypeFor[Record](), reflect.TypeFor[[2]NamedMap](), reflect.TypeFor[[]NamedMap](),
		reflect.TypeFor[*NamedMap](), reflect.TypeFor[chan NamedMap](), reflect.TypeFor[func() NamedMap](),
		reflect.TypeFor[any](),
	} {
		if err := add(typ, nil, nil); err != nil {
			return err
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-type-key", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.Key profiles.\n", len(rows))
	return nil
}

type AnyKey interface{ Key() int }

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
