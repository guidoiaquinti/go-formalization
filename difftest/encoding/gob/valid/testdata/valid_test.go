package gob

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

type leanGobNamedPointer *int

func TestGoLeanGobValid(t *testing.T) {
	var rows strings.Builder
	record := func(value reflect.Value, expected bool) {
		t.Helper()
		kind := value.Kind()
		isNil := 0
		switch kind {
		case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer,
			reflect.Slice, reflect.UnsafePointer:
			if value.IsNil() {
				isNil = 1
			}
		}
		got := valid(value)
		if got != expected {
			t.Fatalf("kind %v nil=%d addressable=%t: got %t, want %t",
				kind, isNil, value.CanAddr(), got, expected)
		}
		fmt.Fprintf(&rows, "%d %d|%t\n", kind, isNil, got)
	}

	n := 3
	var ptr *int
	boxed := any(ptr)
	values := []reflect.Value{
		reflect.ValueOf(true),
		reflect.ValueOf(1), reflect.ValueOf(int8(1)), reflect.ValueOf(int16(1)),
		reflect.ValueOf(int32(1)), reflect.ValueOf(int64(1)),
		reflect.ValueOf(uint(1)), reflect.ValueOf(uint8(1)), reflect.ValueOf(uint16(1)),
		reflect.ValueOf(uint32(1)), reflect.ValueOf(uint64(1)), reflect.ValueOf(uintptr(1)),
		reflect.ValueOf(float32(1)), reflect.ValueOf(float64(1)),
		reflect.ValueOf(complex64(1 + 1i)), reflect.ValueOf(complex128(1 + 1i)),
		reflect.ValueOf([1]int{1}), reflect.ValueOf(make(chan int)), reflect.ValueOf(func() {}),
		reflect.ValueOf(&boxed).Elem(), reflect.ValueOf(map[int]int{1: 1}), reflect.ValueOf(&n),
		reflect.ValueOf([]int{1}), reflect.ValueOf("x"), reflect.ValueOf(struct{ X int }{1}),
		reflect.ValueOf(unsafe.Pointer(&n)),
	}
	for i, value := range values {
		if value.Kind() != reflect.Kind(i+1) {
			t.Fatalf("kind domain omitted kind %d", i+1)
		}
		allocated := reflect.New(value.Type()).Elem()
		zero := reflect.Zero(value.Type())
		zeroAccepted := value.Kind() != reflect.Pointer
		record(zero, zeroAccepted)
		record(allocated, zeroAccepted)
		record(value, true)
		allocated.Set(value)
		record(allocated, true)
	}
	record(reflect.Value{}, false)
	record(reflect.ValueOf(ptr).Elem(), false)
	record(reflect.ValueOf(leanGobNamedPointer(nil)), false)
	record(reflect.ValueOf(leanGobNamedPointer(&n)), true)
	record(reflect.ValueOf(&ptr), true)
	record(reflect.ValueOf((**int)(nil)), false)

	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_VALID"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
