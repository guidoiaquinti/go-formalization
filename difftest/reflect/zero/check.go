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

type namedInt int
type namedPointer *int
type pair struct {
	Number namedInt
	Text   string
}
type nested struct {
	Values [2]pair
	Ref    namedPointer
}
type hidden struct {
	label string
	ref   *int
}

type fixture struct {
	typ    reflect.Type
	native any
	shape  string
}

func typed[T any](shape string) fixture {
	var zero T
	return fixture{reflect.TypeFor[T](), zero, shape}
}

var fixtures = []fixture{
	typed[bool]("1"), typed[int]("2"), typed[int8]("2"), typed[int16]("2"),
	typed[int32]("2"), typed[int64]("2"), typed[namedInt]("2"), typed[uint]("3"),
	typed[uint8]("3"), typed[uint16]("3"), typed[uint32]("3"), typed[uint64]("3"),
	typed[uintptr]("3"), typed[float32]("4"), typed[float64]("4"),
	typed[complex64]("5"), typed[complex128]("5"), typed[string]("6"),
	typed[*int]("7"), typed[namedPointer]("7"), typed[[]int]("7"),
	typed[map[string]int]("7"), typed[func() int]("7"), typed[chan int]("7"),
	typed[chan<- int]("7"), typed[<-chan int]("7"), typed[any]("7"),
	typed[interface{ String() string }]("7"), typed[struct{}]("10"),
	typed[pair]("9 2 6"), typed[nested]("9 8 2 9 2 6 7"), typed[hidden]("9 6 7"),
	typed[[0]int]("8 0 2"), typed[[1]*int]("8 1 7"), typed[[3]float64]("8 3 4"),
	typed[[2][3]string]("8 2 8 3 6"), typed[[2]any]("8 2 7"),
	typed[[1023]byte]("8 1023 3"), typed[[1024]byte]("8 1024 3"),
	typed[[1025]byte]("8 1025 3"), typed[[4096]byte]("8 4096 3"),
}

func render(v reflect.Value) string {
	switch v.Kind() {
	case reflect.Bool:
		return "b" + strconv.FormatBool(v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "i" + strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return "u" + strconv.FormatUint(v.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return "f" + strconv.FormatUint(math.Float64bits(v.Float()), 10)
	case reflect.Complex64, reflect.Complex128:
		z := v.Complex()
		return fmt.Sprintf("c%d:%d", math.Float64bits(real(z)), math.Float64bits(imag(z)))
	case reflect.String:
		return "s" + v.String()
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Func, reflect.Chan, reflect.Interface:
		if v.IsNil() {
			return "nil"
		}
		return "live"
	case reflect.Array:
		parts := make([]string, v.Len())
		for i := range parts {
			parts[i] = render(v.Index(i))
		}
		return "[" + strings.Join(parts, ",") + "]"
	case reflect.Struct:
		parts := make([]string, v.NumField())
		for i := range parts {
			parts[i] = render(v.Field(i))
		}
		return "{" + strings.Join(parts, ",") + "}"
	default:
		panic(fmt.Sprintf("unmodeled Zero result kind %v", v.Kind()))
	}
}

func nilOutcome() (result string) {
	defer func() {
		if caught := recover(); caught != nil {
			result = fmt.Sprint(caught)
		}
	}()
	_ = reflect.Zero(nil)
	return "returned"
}

func run() error {
	const wantPanic = "reflect: Zero(nil)"
	if got := nilOutcome(); got != wantPanic {
		return fmt.Errorf("Zero(nil) outcome %q, want %q", got, wantPanic)
	}
	var input strings.Builder
	input.WriteString("0\n")
	wants := []string{wantPanic}
	for i, f := range fixtures {
		value := reflect.Zero(f.typ)
		if !value.IsValid() || value.Type() != f.typ || value.Kind() != f.typ.Kind() ||
			value.CanAddr() || value.CanSet() || !value.CanInterface() || !reflect.DeepEqual(value.Interface(), f.native) {
			return fmt.Errorf("Zero(%v) disagreed with native Go zero or Value flags", f.typ)
		}
		fmt.Fprintf(&input, "%d %s\n", i+1, f.shape)
		wants = append(wants, fmt.Sprintf("%d %t %t %s", i+1, value.CanAddr(), value.CanSet(), render(value)))
	}
	for i, got := range check.LeanRows("godiff-reflect-zero", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: rendered Go and Lean zero values differ", i)
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.Zero fixtures.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
