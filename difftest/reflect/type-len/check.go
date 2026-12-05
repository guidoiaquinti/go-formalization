package main

import (
	"fmt"
	"log"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type 名前 int
type namedArray [7]string
type record struct {
	Pointer *int
	Value   int64
}

func observe(t reflect.Type) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = "!" + fmt.Sprint(caught)
		}
	}()
	return strconv.Itoa(t.Len())
}

func run() error {
	var input strings.Builder
	var rows []string
	add := func(typ reflect.Type, length int) error {
		got, want := observe(typ), strconv.Itoa(length)
		if got != want {
			return fmt.Errorf("Len(%v): got %q, want %q", typ, got, want)
		}
		fmt.Fprintf(&input, "1 %d %d\n", length, typ.Elem().Size())
		rows = append(rows, got)
		return nil
	}
	for _, fixture := range []struct {
		typ    reflect.Type
		length int
	}{
		{reflect.TypeFor[[0]int](), 0}, {reflect.TypeFor[[1]struct{}](), 1},
		{reflect.TypeFor[[3]名前](), 3}, {reflect.TypeFor[namedArray](), 7},
		{reflect.TypeFor[[3][2]int](), 3}, {reflect.TypeFor[[3]*record](), 3},
	} {
		if err := add(fixture.typ, fixture.length); err != nil {
			return err
		}
	}
	var lengths []int
	for size := range 65 {
		lengths = append(lengths, size)
	}
	lengths = append(lengths, 65, 127, 128, 255, 256, 257, 1024, 4096)
	for _, element := range []reflect.Type{
		reflect.TypeFor[struct{}](), reflect.TypeFor[byte](), reflect.TypeFor[名前](),
		reflect.TypeFor[record](), reflect.TypeFor[string](), reflect.TypeFor[[]byte](),
		reflect.TypeFor[[3]int](), reflect.TypeFor[func()](),
	} {
		for _, size := range lengths {
			if err := add(reflect.ArrayOf(size, element), size); err != nil {
				return err
			}
		}
	}
	// The large descriptors use zero-sized elements and no array values.
	for _, size := range []int{math.MaxInt/2 + 1, math.MaxInt - 1, math.MaxInt} {
		typ := reflect.ArrayOf(size, reflect.TypeFor[struct{}]())
		if typ.Size() != 0 {
			return fmt.Errorf("zero-sized array descriptor %v reports %d bytes", typ, typ.Size())
		}
		if err := add(typ, size); err != nil {
			return err
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[float64](),
		reflect.TypeFor[string](), reflect.TypeFor[名前](), reflect.TypeFor[[]int](),
		reflect.TypeFor[map[int]string](), reflect.TypeFor[chan int](), reflect.TypeFor[record](),
		reflect.TypeFor[*[3]int](), reflect.TypeFor[*namedArray](), reflect.TypeFor[func()](),
		reflect.TypeFor[any](),
	} {
		got, want := observe(typ), "!reflect: Len of non-array type "+typ.String()
		if got != want {
			return fmt.Errorf("Len(%v): got %q, want %q", typ, got, want)
		}
		input.WriteByte('0')
		for _, point := range typ.String() {
			fmt.Fprintf(&input, " %d", point)
		}
		input.WriteByte('\n')
		rows = append(rows, got)
	}
	for i, got := range check.LeanRows("godiff-reflect-type-len", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.Len profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
