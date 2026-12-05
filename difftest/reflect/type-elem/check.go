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
type Array [2]名前
type Queue chan<- 名前
type Mapping map[Other]名前
type Pointer *名前
type Sequence []名前
type Recursive struct {
	Next *Recursive
}
type Instance[T any] struct{ Field T }

func observe(t reflect.Type) (element reflect.Type, panicText string) {
	defer func() {
		if caught := recover(); caught != nil {
			panicText = "!" + fmt.Sprint(caught)
		}
	}()
	return t.Elem(), ""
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
	add := func(typ, origin, key reflect.Type) error {
		want := strconv.Itoa(identity(origin))
		if origin == nil {
			want = "!reflect: Elem of invalid type " + typ.String()
		}
		actual, panicText := observe(typ)
		if actual != origin {
			return fmt.Errorf("Elem(%v): type identity %v, want %v", typ, actual, origin)
		}
		got := strconv.Itoa(identity(actual))
		if panicText != "" {
			got = panicText
		}
		if got != want {
			return fmt.Errorf("Elem(%v): result %q, want %q", typ, got, want)
		}
		fmt.Fprintf(&input, "%d %d %d", typ.Kind(), identity(origin), identity(key))
		if origin == nil {
			for _, point := range typ.String() {
				fmt.Fprintf(&input, " %d", point)
			}
		}
		input.WriteByte('\n')
		rows = append(rows, got)
		return nil
	}
	for _, fixture := range []struct{ typ, element, key reflect.Type }{
		{reflect.TypeFor[Array](), reflect.TypeFor[名前](), nil},
		{reflect.TypeFor[Queue](), reflect.TypeFor[名前](), nil},
		{reflect.TypeFor[Mapping](), reflect.TypeFor[名前](), reflect.TypeFor[Other]()},
		{reflect.TypeFor[Pointer](), reflect.TypeFor[名前](), nil},
		{reflect.TypeFor[Sequence](), reflect.TypeFor[名前](), nil},
		{reflect.TypeFor[*Recursive](), reflect.TypeFor[Recursive](), nil},
		{reflect.TypeFor[chan<- <-chan int](), reflect.TypeFor[<-chan int](), nil},
	} {
		if err := add(fixture.typ, fixture.element, fixture.key); err != nil {
			return err
		}
	}
	for _, element := range []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[名前](), reflect.TypeFor[Other](),
		reflect.TypeFor[struct{}](), reflect.TypeFor[Recursive](), reflect.TypeFor[*Recursive](),
		reflect.TypeFor[Array](), reflect.TypeFor[Mapping](), reflect.TypeFor[[]byte](),
		reflect.TypeFor[func(...int) bool](), reflect.TypeFor[interface{ String() string }](),
		reflect.TypeFor[Instance[名前]](),
	} {
		for _, size := range []int{0, 1, 7} {
			if err := add(reflect.ArrayOf(size, element), element, nil); err != nil {
				return err
			}
		}
		for _, direction := range []reflect.ChanDir{reflect.BothDir, reflect.RecvDir, reflect.SendDir} {
			if err := add(reflect.ChanOf(direction, element), element, nil); err != nil {
				return err
			}
		}
		for _, key := range []reflect.Type{reflect.TypeFor[int](), reflect.TypeFor[string]()} {
			if err := add(reflect.MapOf(key, element), element, key); err != nil {
				return err
			}
		}
		if err := add(reflect.PointerTo(element), element, nil); err != nil {
			return err
		}
		if err := add(reflect.SliceOf(element), element, nil); err != nil {
			return err
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[float64](),
		reflect.TypeFor[complex128](), reflect.TypeFor[string](), reflect.TypeFor[名前](),
		reflect.TypeFor[Other](), reflect.TypeFor[Recursive](), reflect.TypeFor[Instance[名前]](),
		reflect.TypeFor[func(...名前) *Recursive](), reflect.TypeFor[any](),
		reflect.TypeFor[interface{ String() string }](),
	} {
		if err := add(typ, nil, nil); err != nil {
			return err
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-type-elem", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.Elem profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
