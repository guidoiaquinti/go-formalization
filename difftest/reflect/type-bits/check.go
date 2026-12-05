package main

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"
	"unsafe"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type 名前 int16
type NativeWord uintptr
type Real float32
type Complex complex64
type FixedUnsigned uint64

func observedBits(typ reflect.Type) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = "!" + fmt.Sprint(caught)
		}
	}()
	return strconv.Itoa(typ.Bits())
}

func run() error {
	const fixtures = "difftest/reflect/type-bits/testdata/"
	if err := check.TestInPackage("reflect", "TestGoLeanNilRtypeBits", fixtures+"bridge_test.go", fixtures+"type_bits_test.go"); err != nil {
		return err
	}
	var input strings.Builder
	fmt.Fprintln(&input, 0)
	wants := []string{"!reflect: Bits of nil Type"}

	add := func(typ reflect.Type, want string) error {
		if got := observedBits(typ); got != want {
			return fmt.Errorf("%v: Bits returned %q, want %q", typ, got, want)
		}
		fmt.Fprintf(&input, "1 %d %d", typ.Kind(), typ.Size())
		for _, point := range typ.String() {
			fmt.Fprintf(&input, " %d", point)
		}
		input.WriteByte('\n')
		wants = append(wants, want)
		return nil
	}
	for _, witness := range []struct {
		typ  reflect.Type
		bits int
	}{
		{reflect.TypeFor[int](), strconv.IntSize},
		{reflect.TypeFor[int8](), 8},
		{reflect.TypeFor[int16](), 16},
		{reflect.TypeFor[int32](), 32},
		{reflect.TypeFor[int64](), 64},
		{reflect.TypeFor[uint](), strconv.IntSize},
		{reflect.TypeFor[uint8](), 8},
		{reflect.TypeFor[uint16](), 16},
		{reflect.TypeFor[uint32](), 32},
		{reflect.TypeFor[uint64](), 64},
		{reflect.TypeFor[uintptr](), strconv.IntSize},
		{reflect.TypeFor[float32](), 32},
		{reflect.TypeFor[float64](), 64},
		{reflect.TypeFor[complex64](), 64},
		{reflect.TypeFor[complex128](), 128},
		{reflect.TypeFor[名前](), 16},
		{reflect.TypeFor[NativeWord](), strconv.IntSize},
		{reflect.TypeFor[Real](), 32},
		{reflect.TypeFor[Complex](), 64},
		{reflect.TypeFor[FixedUnsigned](), 64},
	} {
		if err := add(witness.typ, strconv.Itoa(witness.bits)); err != nil {
			return err
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[[1]int](), reflect.TypeFor[chan int](),
		reflect.TypeFor[func(int)](), reflect.TypeFor[any](), reflect.TypeFor[map[int]int](),
		reflect.TypeFor[*int](), reflect.TypeFor[[]int](), reflect.TypeFor[string](),
		reflect.TypeFor[struct{ Number int }](), reflect.TypeFor[unsafe.Pointer](),
	} {
		if err := add(typ, "!reflect: Bits of non-arithmetic Type "+typ.String()); err != nil {
			return err
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-type-bits", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.Bits profiles.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
