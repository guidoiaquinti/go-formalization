package reflect_test

import (
	"reflect"
	"runtime"
	"sync/atomic"
	"testing"
	"unsafe"
)

func TestGoLeanRtypeAlignReview(t *testing.T) {
	var zero [0]atomic.Uint64
	var nested [3][0]complex128
	var array [3]uint64
	var padded struct {
		prefix  byte
		counter atomic.Uint64
		tail    byte
	}
	var zeroField struct {
		prefix  byte
		aligned [0]atomic.Uint64
	}
	var record struct {
		prefix byte
		words  [3]uint64
	}
	var pointer *byte
	var scalar bool
	if unsafe.Alignof(zero) != 8 || unsafe.Alignof(padded) != 8 || unsafe.Alignof(zeroField) != 8 {
		t.Fatal("compiler did not preserve the eight-byte atomic alignment")
	}
	cases := []struct {
		typ  reflect.Type
		want uintptr
	}{
		{reflect.TypeOf(&zero).Elem(), unsafe.Alignof(zero)},
		{reflect.TypeOf(&nested).Elem(), unsafe.Alignof(nested)},
		{reflect.TypeOf(&array).Elem(), unsafe.Alignof(array)},
		{reflect.TypeOf(&padded).Elem(), unsafe.Alignof(padded)},
		{reflect.TypeOf(&zeroField).Elem(), unsafe.Alignof(zeroField)},
		{reflect.TypeOf(&record).Elem(), unsafe.Alignof(record)},
		{reflect.TypeOf(&pointer).Elem(), unsafe.Alignof(pointer)},
		{reflect.TypeOf(&scalar).Elem(), unsafe.Alignof(scalar)},
	}
	sizeFailures, firstFieldFailures, differentBytes := 0, 0, 0
	for _, c := range cases {
		variable, field := reflect.GoLeanFieldAlignMetadata(c.typ)
		if got := c.typ.Align(); got != int(c.want) || uintptr(variable) != c.want {
			t.Errorf("%v: Align=%d, stored variable byte=%d, compiler alignment=%d", c.typ, got, variable, c.want)
		}
		if c.typ.Size() != c.want {
			sizeFailures++
		}
		if c.typ.Kind() == reflect.Struct && c.typ.Field(0).Type.Align() != int(c.want) {
			firstFieldFailures++
		}
		if variable != field {
			differentBytes++
		}
	}
	if sizeFailures != 6 || firstFieldFailures != 3 {
		t.Fatalf("mutation failures: size instead of alignment %d; first-field alignment %d", sizeFailures, firstFieldFailures)
	}
	t.Logf("%s/%s: %d controls passed, %d unequal alignment-byte descriptors; mutants failed %d and %d.",
		runtime.GOOS, runtime.GOARCH, len(cases), differentBytes, sizeFailures, firstFieldFailures)
}
