package main

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type namedFunc func(string, ...int) (bool, error)
type 名前 int

type methods struct{}

func (methods) Fixed(_ []byte)                     {}
func (methods) Variadic(_ string, _ ...byte) error { return nil }

func observe(typ reflect.Type) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = "!" + fmt.Sprint(caught)
		}
	}()
	return strconv.FormatBool(typ.IsVariadic())
}

func run() error {
	var input strings.Builder
	var wants []string
	add := func(typ reflect.Type, width int, variadic bool) error {
		want := strconv.FormatBool(variadic)
		if got := observe(typ); got != want {
			return fmt.Errorf("%v: IsVariadic returned %q, want %q", typ, got, want)
		}
		if variadic {
			width += 1 << 15
		}
		fmt.Fprintf(&input, "1 %d\n", width)
		wants = append(wants, want)
		return nil
	}
	for _, witness := range []struct {
		typ      reflect.Type
		outputs  int
		variadic bool
	}{
		{reflect.TypeFor[func()](), 0, false},
		{reflect.TypeFor[func(...int)](), 0, true},
		{reflect.TypeFor[func([]int) (int, bool)](), 2, false},
		{reflect.TypeFor[namedFunc](), 2, true},
		{reflect.TypeFor[func(func(...int)) func(...int)](), 1, false},
		{reflect.TypeOf(methods{}.Fixed), 0, false},
		{reflect.TypeOf(methods{}.Variadic), 1, true},
		{reflect.TypeOf(methods.Variadic), 1, true},
	} {
		if err := add(witness.typ, witness.outputs, witness.variadic); err != nil {
			return err
		}
	}
	types := []reflect.Type{reflect.TypeFor[int](), reflect.TypeFor[[]byte](), reflect.TypeFor[名前]()}
	counts := []int{0, 1, 2, 3, 7, 8, 15, 16, 31, 32, 63, 64, 110, 111, 112}
	for _, width := range counts {
		outputs := make([]reflect.Type, width)
		for j := range outputs {
			outputs[j] = types[j%len(types)]
		}
		for _, tail := range types {
			for _, leading := range []int{0, 1, 3, 7, 15} {
				args := make([]reflect.Type, leading, leading+1)
				for i := range args {
					args[i] = types[i%len(types)]
				}
				args = append(args, reflect.SliceOf(tail))
				for _, variadic := range []bool{false, true} {
					if err := add(reflect.FuncOf(args, outputs, variadic), width, variadic); err != nil {
						return err
					}
				}
			}
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[名前](), reflect.TypeFor[struct{ Func func(...int) }](),
		reflect.TypeFor[[]func(...int)](), reflect.TypeFor[*func(...int)](),
		reflect.TypeFor[map[int]func(...int)](), reflect.TypeFor[chan func(...int)](),
		reflect.TypeFor[interface{ Call(...int) }](),
	} {
		want := "!reflect: IsVariadic of non-func type " + typ.String()
		if got := observe(typ); got != want {
			return fmt.Errorf("%v: got %q, want %q", typ, got, want)
		}
		input.WriteByte('0')
		for _, point := range typ.String() {
			fmt.Fprintf(&input, " %d", point)
		}
		input.WriteByte('\n')
		wants = append(wants, want)
	}
	for i, got := range check.LeanRows("godiff-reflect-type-is-variadic", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.IsVariadic profiles.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
