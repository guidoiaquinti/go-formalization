package reflect_test

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"sync/atomic"
	"testing"
	"unsafe"
)

type namedAlignmentWord uint64
type mixedAlignmentRecord struct {
	Tag     byte
	Data    uint64
	Pointer *byte
}
type atomicAlignmentRecord struct {
	Tag   byte
	Value atomic.Int64
}
type zeroAlignmentRecord struct {
	Value [0]atomic.Uint64
}

func variableAlignmentOracle[T any]() (reflect.Type, uintptr) {
	var value T
	return reflect.TypeFor[T](), unsafe.Alignof(value)
}

func verifyStaticVariableAlignment[T any](emit func(reflect.Type, uintptr)) {
	typ, align := variableAlignmentOracle[T]()
	emit(typ, align)
}

func TestGoLeanRtypeAlign(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_REFLECT_TYPE_ALIGN"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	var distinct int
	emit := func(typ reflect.Type, want uintptr) {
		t.Helper()
		variable, field := reflect.GoLeanFieldAlignMetadata(typ)
		if got := typ.Align(); got != int(want) || uintptr(variable) != want {
			t.Fatalf("%v: Align=%d, stored variable byte=%d, compiler variable alignment=%d", typ, got, variable, want)
		}
		if variable != field {
			distinct++
		}
		fmt.Fprintf(rows, "%d %d|%d\n", variable, field, want)
	}
	verifyStaticVariableAlignment[bool](emit)
	verifyStaticVariableAlignment[byte](emit)
	verifyStaticVariableAlignment[int8](emit)
	verifyStaticVariableAlignment[int16](emit)
	verifyStaticVariableAlignment[int32](emit)
	verifyStaticVariableAlignment[int64](emit)
	verifyStaticVariableAlignment[int](emit)
	verifyStaticVariableAlignment[uint](emit)
	verifyStaticVariableAlignment[uintptr](emit)
	verifyStaticVariableAlignment[namedAlignmentWord](emit)
	verifyStaticVariableAlignment[float32](emit)
	verifyStaticVariableAlignment[float64](emit)
	verifyStaticVariableAlignment[complex64](emit)
	verifyStaticVariableAlignment[complex128](emit)
	verifyStaticVariableAlignment[string](emit)
	verifyStaticVariableAlignment[*int](emit)
	verifyStaticVariableAlignment[unsafe.Pointer](emit)
	verifyStaticVariableAlignment[[]byte](emit)
	verifyStaticVariableAlignment[map[string]int](emit)
	verifyStaticVariableAlignment[chan int](emit)
	verifyStaticVariableAlignment[func(...int) bool](emit)
	verifyStaticVariableAlignment[any](emit)
	verifyStaticVariableAlignment[atomic.Int64](emit)
	verifyStaticVariableAlignment[atomic.Uint64](emit)
	verifyStaticVariableAlignment[mixedAlignmentRecord](emit)
	verifyStaticVariableAlignment[atomicAlignmentRecord](emit)
	verifyStaticVariableAlignment[zeroAlignmentRecord](emit)
	verifyStaticVariableAlignment[struct{}](emit)
	verifyStaticVariableAlignment[[0]atomic.Uint64](emit)
	verifyStaticVariableAlignment[[4]complex128](emit)
	verifyStaticVariableAlignment[[3][0]complex128](emit)
	verifyStaticVariableAlignment[struct {
		Ptr  *int
		Tail struct{}
	}](emit)

	_, wordAlign := variableAlignmentOracle[uint64]()
	_, interfaceAlign := variableAlignmentOracle[any]()
	_, atomicAlign := variableAlignmentOracle[atomic.Uint64]()
	for _, elem := range []struct {
		typ   reflect.Type
		align uintptr
	}{
		{reflect.TypeFor[uint64](), wordAlign}, {reflect.TypeFor[any](), interfaceAlign},
		{reflect.TypeFor[atomic.Uint64](), atomicAlign},
	} {
		for _, size := range []int{0, 1, 7, 32} {
			emit(reflect.ArrayOf(size, elem.typ), elem.align)
		}
	}
	_, mixedAlign := variableAlignmentOracle[mixedAlignmentRecord]()
	emit(reflect.StructOf([]reflect.StructField{
		{Name: "Tag", Type: reflect.TypeFor[byte](), Tag: `probe:"tag"`},
		{Name: "Data", Type: reflect.TypeFor[uint64](), Tag: `probe:"data"`},
		{Name: "Pointer", Type: reflect.TypeFor[*byte](), Tag: `probe:"pointer"`},
	}), mixedAlign)
	t.Logf("%s/%s compiler oracle; %d descriptors with differing alignment bytes", runtime.GOOS, runtime.GOARCH, distinct)
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
