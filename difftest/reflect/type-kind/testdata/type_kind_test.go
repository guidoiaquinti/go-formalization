package reflect_test

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"testing"
	"unsafe"
)

type 名前 int
type probeMap map[string]int
type probeSlice []byte
type probeChannel chan<- byte
type probeStruct struct{ Pointer *int }
type probeFunc func(...int) bool

func TestGoLeanRtypeKind(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_REFLECT_TYPE_KIND"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	flagsForKind := make(map[reflect.Kind]uint8)
	var distinctFlags bool
	emit := func(typ reflect.Type, want reflect.Kind) {
		t.Helper()
		stored, flags := reflect.GoLeanKindDescriptor(typ)
		if got := typ.Kind(); got != want || reflect.Kind(stored) != want {
			t.Fatalf("%v: Kind=%v, stored byte=%d, want %v", typ, got, stored, want)
		}
		if previous, ok := flagsForKind[want]; ok && previous != flags {
			distinctFlags = true
		}
		flagsForKind[want] = flags
		fmt.Fprintf(rows, "%d %d|%d\n", stored, flags, want)
	}
	for _, witness := range []struct {
		typ  reflect.Type
		kind reflect.Kind
	}{
		{reflect.TypeFor[bool](), reflect.Bool}, {reflect.TypeFor[int](), reflect.Int},
		{reflect.TypeFor[int8](), reflect.Int8}, {reflect.TypeFor[int16](), reflect.Int16},
		{reflect.TypeFor[int32](), reflect.Int32}, {reflect.TypeFor[int64](), reflect.Int64},
		{reflect.TypeFor[uint](), reflect.Uint}, {reflect.TypeFor[uint8](), reflect.Uint8},
		{reflect.TypeFor[uint16](), reflect.Uint16}, {reflect.TypeFor[uint32](), reflect.Uint32},
		{reflect.TypeFor[uint64](), reflect.Uint64}, {reflect.TypeFor[uintptr](), reflect.Uintptr},
		{reflect.TypeFor[float32](), reflect.Float32}, {reflect.TypeFor[float64](), reflect.Float64},
		{reflect.TypeFor[complex64](), reflect.Complex64}, {reflect.TypeFor[complex128](), reflect.Complex128},
		{reflect.TypeFor[[1]int](), reflect.Array}, {reflect.TypeFor[chan int](), reflect.Chan},
		{reflect.TypeFor[func()](), reflect.Func}, {reflect.TypeFor[any](), reflect.Interface},
		{reflect.TypeFor[map[string]int](), reflect.Map}, {reflect.TypeFor[*int](), reflect.Pointer},
		{reflect.TypeFor[[]byte](), reflect.Slice}, {reflect.TypeFor[string](), reflect.String},
		{reflect.TypeFor[struct{}](), reflect.Struct}, {reflect.TypeFor[unsafe.Pointer](), reflect.UnsafePointer},
		{reflect.TypeFor[名前](), reflect.Int}, {reflect.TypeFor[probeMap](), reflect.Map},
		{reflect.TypeFor[probeSlice](), reflect.Slice}, {reflect.TypeFor[probeChannel](), reflect.Chan},
		{reflect.TypeFor[probeStruct](), reflect.Struct}, {reflect.TypeFor[probeFunc](), reflect.Func},
	} {
		emit(witness.typ, witness.kind)
	}
	for _, element := range []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[名前](), reflect.TypeFor[struct{}](),
		reflect.TypeFor[probeStruct](), reflect.TypeFor[any](), reflect.TypeFor[probeFunc](),
	} {
		for _, size := range []int{0, 1, 7} {
			emit(reflect.ArrayOf(size, element), reflect.Array)
		}
		for _, dir := range []reflect.ChanDir{reflect.BothDir, reflect.RecvDir, reflect.SendDir} {
			emit(reflect.ChanOf(dir, element), reflect.Chan)
		}
		emit(reflect.PointerTo(element), reflect.Pointer)
		emit(reflect.SliceOf(element), reflect.Slice)
		emit(reflect.MapOf(reflect.TypeFor[string](), element), reflect.Map)
	}
	if !distinctFlags {
		t.Fatal("no shared kind was represented by distinct descriptor flags")
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
