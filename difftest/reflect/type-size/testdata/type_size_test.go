package reflect_test

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"reflect"
	"strconv"
	"sync/atomic"
	"testing"
	"unsafe"
)

type sizeWord int
type sizeRecord struct {
	Tag  byte
	Item uintptr
	End  [0]atomic.Uint64
}

func staticSize[T any]() (reflect.Type, uintptr) {
	var zero T
	return reflect.TypeFor[T](), unsafe.Sizeof(zero)
}

func verifyStaticSize[T any](emit func(reflect.Type, uintptr)) {
	emit(staticSize[T]())
}

func TestGoLeanRtypeSize(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_REFLECT_TYPE_SIZE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows := bufio.NewWriter(file)
	emit := func(typ reflect.Type, want uintptr) {
		t.Helper()
		size, alignment := reflect.GoLeanSizeMetadata(typ)
		if got := typ.Size(); got != want || size != want {
			t.Fatalf("%v: Size=%d, stored size=%d, expected=%d", typ, got, size, want)
		}
		fmt.Fprintf(rows, "%d %d %d|%d\n", strconv.IntSize, size, alignment, want)
	}
	verifyStaticSize[bool](emit)
	verifyStaticSize[int8](emit)
	verifyStaticSize[int16](emit)
	verifyStaticSize[int32](emit)
	verifyStaticSize[int64](emit)
	verifyStaticSize[sizeWord](emit)
	verifyStaticSize[uint](emit)
	verifyStaticSize[uintptr](emit)
	verifyStaticSize[float32](emit)
	verifyStaticSize[float64](emit)
	verifyStaticSize[complex64](emit)
	verifyStaticSize[complex128](emit)
	verifyStaticSize[string](emit)
	verifyStaticSize[*int](emit)
	verifyStaticSize[[]byte](emit)
	verifyStaticSize[map[string]int](emit)
	verifyStaticSize[chan int](emit)
	verifyStaticSize[func(int) bool](emit)
	verifyStaticSize[any](emit)
	verifyStaticSize[interface{ String() string }](emit)
	verifyStaticSize[atomic.Int64](emit)
	verifyStaticSize[struct{}](emit)
	verifyStaticSize[[0]atomic.Uint64](emit)
	verifyStaticSize[[4]complex128](emit)
	verifyStaticSize[[3][0]int](emit)
	verifyStaticSize[sizeRecord](emit)

	atomicType, atomicBytes := staticSize[atomic.Uint64]()
	wordType, wordBytes := staticSize[uintptr]()
	emptyType, emptyBytes := staticSize[struct{}]()
	for _, elem := range []struct {
		typ  reflect.Type
		size uintptr
	}{{atomicType, atomicBytes}, {wordType, wordBytes}, {emptyType, emptyBytes}} {
		for _, length := range []int{0, 1, 7, 32} {
			emit(reflect.ArrayOf(length, elem.typ), uintptr(length)*elem.size)
		}
	}

	_, structSize := staticSize[sizeRecord]()
	emit(reflect.StructOf([]reflect.StructField{
		{Name: "Tag", Type: reflect.TypeFor[byte](), Tag: `probe:"tag"`},
		{Name: "Item", Type: reflect.TypeFor[uintptr](), Tag: `probe:"item"`},
		{Name: "End", Type: reflect.TypeFor[[0]atomic.Uint64]()},
	}), structSize)

	// These are descriptors only. No array values or storage are created.
	wideType, wideBytes := staticSize[uint16]()
	emit(reflect.ArrayOf(math.MaxInt, wideType), uintptr(math.MaxInt)*wideBytes)
	emit(reflect.ArrayOf(math.MaxInt, emptyType), 0)

	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
