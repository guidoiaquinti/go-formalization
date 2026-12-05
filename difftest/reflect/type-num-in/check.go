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
type NamedFunction func(float64, ...byte) error
type Signature[T any] func(T, ...T) (T, bool)

type Receiver struct{}

func (Receiver) Fixed(_ []int)                   {}
func (Receiver) Variadic(_ int, _ ...string) int { return 0 }

func observe(t reflect.Type) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = "!" + fmt.Sprint(caught)
		}
	}()
	return strconv.Itoa(t.NumIn())
}

func run() error {
	var input strings.Builder
	var rows []string
	add := func(typ reflect.Type, params int) error {
		want, got := strconv.Itoa(params), observe(typ)
		if got != want {
			return fmt.Errorf("NumIn(%v) = %q, want %q", typ, got, want)
		}
		variadic := 0
		if typ.IsVariadic() {
			variadic = 1
		}
		fmt.Fprintf(&input, "1 %d %d %d\n", params, typ.NumOut(), variadic)
		rows = append(rows, got)
		return nil
	}
	for _, witness := range []struct {
		typ   reflect.Type
		count int
	}{
		{reflect.TypeFor[func()](), 0},
		{reflect.TypeFor[func(int)](), 1},
		{reflect.TypeFor[func([]int)](), 1},
		{reflect.TypeFor[func(...int)](), 1},
		{reflect.TypeFor[func(int, ...string) (int, bool)](), 2},
		{reflect.TypeFor[NamedFunction](), 2},
		{reflect.TypeFor[Signature[名前]](), 2},
		{reflect.TypeOf(Receiver{}.Fixed), 1},
		{reflect.TypeOf(Receiver.Fixed), 2},
		{reflect.TypeOf(Receiver{}.Variadic), 2},
		{reflect.TypeOf(Receiver.Variadic), 3},
	} {
		if err := add(witness.typ, witness.count); err != nil {
			return err
		}
	}
	var counts []int
	for n := range 17 {
		counts = append(counts, n)
	}
	counts = append(counts, 31, 32, 63, 64, 111, 112, 127, 128)
	elements := []reflect.Type{reflect.TypeFor[int](), reflect.TypeFor[名前](), reflect.TypeFor[string]()}
	for _, count := range counts {
		args := make([]reflect.Type, count)
		for i := range args {
			args[i] = elements[i%len(elements)]
		}
		if count > 0 {
			args[count-1] = reflect.TypeFor[[]名前]()
		}
		for _, outputCount := range []int{0, 1, 2, 7, 16} {
			if count+outputCount > 128 {
				continue
			}
			outputs := make([]reflect.Type, outputCount)
			for i := range outputs {
				outputs[i] = elements[i%len(elements)]
			}
			if err := add(reflect.FuncOf(args, outputs, false), count); err != nil {
				return err
			}
			if count > 0 {
				if err := add(reflect.FuncOf(args, outputs, true), count); err != nil {
					return err
				}
			}
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[float64](),
		reflect.TypeFor[名前](), reflect.TypeFor[string](), reflect.TypeFor[Receiver](),
		reflect.TypeFor[*NamedFunction](), reflect.TypeFor[[1]NamedFunction](),
		reflect.TypeFor[[]NamedFunction](), reflect.TypeFor[map[int]NamedFunction](),
		reflect.TypeFor[chan NamedFunction](), reflect.TypeFor[any](),
		reflect.TypeFor[interface{ Probe(...int) int }](),
	} {
		want, got := "!reflect: NumIn of non-func type "+typ.String(), observe(typ)
		if got != want {
			return fmt.Errorf("NumIn(%v) = %q, want %q", typ, got, want)
		}
		input.WriteByte('0')
		for _, point := range typ.String() {
			fmt.Fprintf(&input, " %d", point)
		}
		input.WriteByte('\n')
		rows = append(rows, got)
	}
	for i, got := range check.LeanRows("godiff-reflect-type-num-in", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.NumIn profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
