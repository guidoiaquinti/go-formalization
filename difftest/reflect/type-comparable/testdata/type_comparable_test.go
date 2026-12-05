package reflect_test

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"testing"
	"unsafe"
)

type comparableName int
type comparableSlice []comparableName
type comparableRecord struct {
	X int
	Y [2]string
}
type incomparableBlank struct {
	X int
	_ []byte
}
type comparableInterface interface{ Probe() }
type comparableWrapper struct{ Payload any }

func equalWithoutPanic(value any) (equal bool) {
	defer func() {
		if recover() != nil {
			equal = false
		}
	}()
	return value == value
}

func writeComparableShape(rows *bufio.Writer, typ reflect.Type) {
	switch typ.Kind() {
	case reflect.Array:
		fmt.Fprintf(rows, "17 %d ", typ.Len())
		writeComparableShape(rows, typ.Elem())
	case reflect.Struct:
		for i := range typ.NumField() {
			fmt.Fprint(rows, "101 ")
			writeComparableShape(rows, typ.Field(i).Type)
			fmt.Fprint(rows, " ")
		}
		fmt.Fprint(rows, "100")
	default:
		fmt.Fprint(rows, int(typ.Kind()))
	}
}

func TestGoLeanRtypeComparable(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_REFLECT_TYPE_COMPARABLE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	emit := func(typ reflect.Type) {
		t.Helper()
		want := equalWithoutPanic(reflect.Zero(typ).Interface())
		if got, metadata := typ.Comparable(), reflect.GoLeanTypeComparableMetadata(typ); got != want || metadata != want {
			t.Fatalf("%v: Comparable=%t, equality slot=%t, native comparison at zero=%t", typ, got, metadata, want)
		}
		writeComparableShape(rows, typ)
		fmt.Fprintf(rows, "|%t\n", want)
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[int8](),
		reflect.TypeFor[int16](), reflect.TypeFor[int32](), reflect.TypeFor[int64](),
		reflect.TypeFor[uint](), reflect.TypeFor[uint8](), reflect.TypeFor[uint16](),
		reflect.TypeFor[uint32](), reflect.TypeFor[uint64](), reflect.TypeFor[uintptr](),
		reflect.TypeFor[float32](), reflect.TypeFor[float64](), reflect.TypeFor[complex64](),
		reflect.TypeFor[complex128](), reflect.TypeFor[[1]int](), reflect.TypeFor[chan int](),
		reflect.TypeFor[func()](), reflect.TypeFor[any](), reflect.TypeFor[map[int]int](),
		reflect.TypeFor[*[]byte](), reflect.TypeFor[[]byte](), reflect.TypeFor[string](),
		reflect.TypeFor[struct{}](), reflect.TypeFor[unsafe.Pointer](), reflect.TypeFor[comparableName](),
		reflect.TypeFor[comparableSlice](), reflect.TypeFor[comparableRecord](), reflect.TypeFor[incomparableBlank](),
		reflect.TypeFor[comparableInterface](), reflect.TypeFor[comparableWrapper](),
	} {
		emit(typ)
	}
	bases := []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[any](), reflect.TypeFor[comparableRecord](),
		reflect.TypeFor[comparableSlice](), reflect.TypeFor[map[int]int](),
		reflect.TypeFor[func()](), reflect.TypeFor[[0][]int](),
	}
	for _, element := range bases {
		for _, size := range []int{0, 1, 7} {
			emit(reflect.ArrayOf(size, element))
		}
	}
	for _, first := range bases {
		for _, second := range bases {
			emit(reflect.StructOf([]reflect.StructField{{Name: "First", Type: first}, {Name: "Second", Type: second}}))
		}
	}
	for _, fixture := range []struct {
		value      any
		comparable bool
	}{
		{nil, true}, {comparableName(1), true}, {[]int(nil), false}, {(map[int]int)(nil), false},
		{(func())(nil), false}, {comparableWrapper{Payload: []int(nil)}, false},
	} {
		holder := fixture.value
		v := reflect.ValueOf(&holder).Elem()
		if !v.Type().Comparable() || v.Comparable() != fixture.comparable ||
			equalWithoutPanic(holder) != fixture.comparable {
			t.Fatalf("interface with %T: type comparable=%t, value comparable=%t, expected value=%t",
				holder, v.Type().Comparable(), v.Comparable(), fixture.comparable)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
