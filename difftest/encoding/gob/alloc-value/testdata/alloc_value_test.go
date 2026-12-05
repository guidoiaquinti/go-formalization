package gob

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

type leanAllocNamedInt int16
type leanAllocNamedText string
type leanAllocNamedSlice []byte
type leanAllocStringer string

func (s leanAllocStringer) String() string { return string(s) }

func TestGoLeanAllocValue(t *testing.T) {
	types := []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[int8](),
		reflect.TypeFor[int16](), reflect.TypeFor[int32](), reflect.TypeFor[int64](),
		reflect.TypeFor[uint](), reflect.TypeFor[uint8](), reflect.TypeFor[uint16](),
		reflect.TypeFor[uint32](), reflect.TypeFor[uint64](), reflect.TypeFor[uintptr](),
		reflect.TypeFor[float32](), reflect.TypeFor[float64](), reflect.TypeFor[complex64](),
		reflect.TypeFor[complex128](), reflect.TypeFor[string](), reflect.TypeFor[unsafe.Pointer](),
		reflect.TypeFor[any](), reflect.TypeFor[fmt.Stringer](), reflect.TypeFor[func(int) bool](),
		reflect.TypeFor[chan int](), reflect.TypeFor[<-chan int](), reflect.TypeFor[chan<- int](),
		reflect.TypeFor[map[string]int](), reflect.TypeFor[[]byte](), reflect.TypeFor[*int](),
		reflect.TypeFor[**int](), reflect.TypeFor[leanAllocNamedInt](),
		reflect.TypeFor[leanAllocNamedText](), reflect.TypeFor[leanAllocNamedSlice](),
		reflect.TypeFor[struct{}](), reflect.TypeFor[struct{ B byte }](),
		reflect.TypeFor[struct {
			I int
			S string
		}](), reflect.TypeFor[struct{ A [0]int }](),
	}
	for _, base := range []reflect.Type{reflect.TypeFor[int8](), reflect.TypeFor[string](), reflect.TypeFor[*int](), reflect.TypeFor[struct{}]()} {
		for _, size := range []int{0, 1, 2, 7, 32} {
			types = append(types, reflect.ArrayOf(size, base))
		}
	}
	marker := 1
	var setMarker func(reflect.Value)
	setMarker = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Bool:
			v.SetBool(true)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			v.SetInt(-7)
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			v.SetUint(9)
		case reflect.Float32, reflect.Float64:
			v.SetFloat(1.25)
		case reflect.Complex64, reflect.Complex128:
			v.SetComplex(complex(1, -2))
		case reflect.String:
			v.SetString("marker")
		case reflect.UnsafePointer:
			v.SetPointer(unsafe.Pointer(&marker))
		case reflect.Interface:
			v.Set(reflect.ValueOf(leanAllocStringer("marker")))
		case reflect.Func:
			v.Set(reflect.MakeFunc(v.Type(), func([]reflect.Value) []reflect.Value {
				return []reflect.Value{reflect.ValueOf(true)}
			}))
		case reflect.Chan:
			ch := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, v.Type().Elem()), 0)
			v.Set(ch.Convert(v.Type()))
		case reflect.Map:
			v.Set(reflect.MakeMap(v.Type()))
		case reflect.Slice:
			v.Set(reflect.MakeSlice(v.Type(), 0, 0))
		case reflect.Pointer:
			v.Set(reflect.New(v.Type().Elem()))
		case reflect.Array:
			setMarker(v.Index(0))
		case reflect.Struct:
			setMarker(v.Field(0))
		default:
			t.Fatalf("no marker for type %v", v.Type())
		}
	}
	var rows strings.Builder
	nilPanics := func() (outcome bool) {
		defer func() { outcome = recover() != nil }()
		allocValue(nil)
		return false
	}()
	if !nilPanics {
		t.Fatal("allocValue(nil) unexpectedly returned")
	}
	fmt.Fprintln(&rows, "-1 0|panic")
	for token, typ := range types {
		first, second := allocValue(typ), allocValue(typ)
		if first.Type() != typ || second.Type() != typ || !first.IsZero() || !second.IsZero() ||
			!first.CanAddr() || !first.CanSet() || !first.CanInterface() ||
			!second.CanAddr() || !second.CanSet() || !second.CanInterface() {
			t.Fatalf("allocation of %v did not return writable addressable zero values", typ)
		}
		nonzero := 0
		if typ.Size() != 0 {
			nonzero = 1
			if first.Addr().Pointer() == second.Addr().Pointer() {
				t.Fatalf("allocations for %v shared a nonzero-size address", typ)
			}
			setMarker(first)
			if first.IsZero() || !second.IsZero() {
				t.Fatalf("write to an allocation of %v did not remain independent", typ)
			}
		}
		fmt.Fprintf(&rows, "%d %d|%d 1 1 1 1 %d\n", token, nonzero, token, nonzero)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_ALLOC_VALUE_ROWS"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
