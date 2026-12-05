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

func openFieldAlignmentOracle[T any]() (reflect.Type, uintptr, uintptr) {
	var record struct {
		prefix byte
		value  T
	}
	return reflect.TypeFor[T](), unsafe.Alignof(record.value), unsafe.Offsetof(record.value)
}

func verifyStaticFieldAlignment[T any](t *testing.T, emit func(reflect.Type, uintptr)) {
	t.Helper()
	typ, align, offset := openFieldAlignmentOracle[T]()
	if offset != align {
		t.Fatalf("%v: compiler field alignment %d, one-byte-prefix field offset %d", typ, align, offset)
	}
	emit(typ, align)
}

func TestGoLeanRtypeFieldAlign(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_REFLECT_TYPE_FIELD_ALIGN"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	var distinct int
	emit := func(typ reflect.Type, want uintptr) {
		t.Helper()
		variable, field := reflect.GoLeanFieldAlignMetadata(typ)
		if got := typ.FieldAlign(); got != int(want) || uintptr(field) != want {
			t.Fatalf("%v: FieldAlign=%d, stored field byte=%d, compiler field alignment=%d", typ, got, field, want)
		}
		if variable != field {
			distinct++
		}
		fmt.Fprintf(rows, "%d %d|%d\n", variable, field, want)
	}
	verifyStaticFieldAlignment[bool](t, emit)
	verifyStaticFieldAlignment[byte](t, emit)
	verifyStaticFieldAlignment[int8](t, emit)
	verifyStaticFieldAlignment[int16](t, emit)
	verifyStaticFieldAlignment[int32](t, emit)
	verifyStaticFieldAlignment[int64](t, emit)
	verifyStaticFieldAlignment[int](t, emit)
	verifyStaticFieldAlignment[uint](t, emit)
	verifyStaticFieldAlignment[uintptr](t, emit)
	verifyStaticFieldAlignment[namedAlignmentWord](t, emit)
	verifyStaticFieldAlignment[float32](t, emit)
	verifyStaticFieldAlignment[float64](t, emit)
	verifyStaticFieldAlignment[complex64](t, emit)
	verifyStaticFieldAlignment[complex128](t, emit)
	verifyStaticFieldAlignment[string](t, emit)
	verifyStaticFieldAlignment[*int](t, emit)
	verifyStaticFieldAlignment[unsafe.Pointer](t, emit)
	verifyStaticFieldAlignment[[]byte](t, emit)
	verifyStaticFieldAlignment[map[string]int](t, emit)
	verifyStaticFieldAlignment[chan int](t, emit)
	verifyStaticFieldAlignment[func(...int) bool](t, emit)
	verifyStaticFieldAlignment[any](t, emit)
	verifyStaticFieldAlignment[atomic.Int64](t, emit)
	verifyStaticFieldAlignment[atomic.Uint64](t, emit)
	verifyStaticFieldAlignment[mixedAlignmentRecord](t, emit)
	verifyStaticFieldAlignment[atomicAlignmentRecord](t, emit)
	verifyStaticFieldAlignment[zeroAlignmentRecord](t, emit)
	verifyStaticFieldAlignment[struct{}](t, emit)
	verifyStaticFieldAlignment[[0]atomic.Uint64](t, emit)
	verifyStaticFieldAlignment[[4]complex128](t, emit)

	_, wordAlign, _ := openFieldAlignmentOracle[uint64]()
	_, interfaceAlign, _ := openFieldAlignmentOracle[any]()
	_, atomicAlign, _ := openFieldAlignmentOracle[atomic.Uint64]()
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
	_, mixedAlign, _ := openFieldAlignmentOracle[mixedAlignmentRecord]()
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
