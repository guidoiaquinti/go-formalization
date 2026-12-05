package reflect_test

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type leanMakeIntSource int
type leanMakeInt int
type leanMakeInt8 int8
type leanMakeInt16 int16
type leanMakeInt32 int32
type leanMakeInt64 int64
type leanMakeUint uint
type leanMakeUint8 uint8
type leanMakeUint16 uint16
type leanMakeUint32 uint32
type leanMakeUint64 uint64
type leanMakeUintptr uintptr

func TestGoLeanMakeInt(t *testing.T) {
	targets := []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[int8](), reflect.TypeFor[int16](),
		reflect.TypeFor[int32](), reflect.TypeFor[int64](), reflect.TypeFor[leanMakeInt](),
		reflect.TypeFor[leanMakeInt8](), reflect.TypeFor[leanMakeInt16](),
		reflect.TypeFor[leanMakeInt32](), reflect.TypeFor[leanMakeInt64](),
		reflect.TypeFor[uint](), reflect.TypeFor[uint8](), reflect.TypeFor[uint16](),
		reflect.TypeFor[uint32](), reflect.TypeFor[uint64](), reflect.TypeFor[uintptr](),
		reflect.TypeFor[leanMakeUint](), reflect.TypeFor[leanMakeUint8](),
		reflect.TypeFor[leanMakeUint16](), reflect.TypeFor[leanMakeUint32](),
		reflect.TypeFor[leanMakeUint64](), reflect.TypeFor[leanMakeUintptr](),
	}
	shapes := []reflect.Value{
		reflect.ValueOf(1), reflect.ValueOf(new(int)).Elem(),
		reflect.ValueOf(&struct{ hidden int }{1}).Elem().Field(0),
		reflect.ValueOf(&struct{ leanMakeIntSource }{1}).Elem().Field(0),
	}
	var rows strings.Builder
	record := func(bits uint64, mode, id int) {
		t.Helper()
		target := targets[id]
		result, flags := reflect.GoLeanMakeInt(shapes[mode], bits, target)
		ro, permission := 0, uint(0)
		if mode >= 2 {
			ro, permission = 1, 32
		}
		wantFlags := uint(target.Kind()) + 128 + permission
		var got, expected string
		switch target.Kind() {
		case reflect.Int:
			expected = strconv.FormatInt(int64(int(bits)), 10)
		case reflect.Int8:
			expected = strconv.FormatInt(int64(int8(bits)), 10)
		case reflect.Int16:
			expected = strconv.FormatInt(int64(int16(bits)), 10)
		case reflect.Int32:
			expected = strconv.FormatInt(int64(int32(bits)), 10)
		case reflect.Int64:
			expected = strconv.FormatInt(int64(bits), 10)
		case reflect.Uint:
			expected = strconv.FormatUint(uint64(uint(bits)), 10)
		case reflect.Uint8:
			expected = strconv.FormatUint(uint64(uint8(bits)), 10)
		case reflect.Uint16:
			expected = strconv.FormatUint(uint64(uint16(bits)), 10)
		case reflect.Uint32:
			expected = strconv.FormatUint(uint64(uint32(bits)), 10)
		case reflect.Uint64:
			expected = strconv.FormatUint(bits, 10)
		case reflect.Uintptr:
			expected = strconv.FormatUint(uint64(uintptr(bits)), 10)
		}
		if target.Kind() <= reflect.Int64 {
			got = strconv.FormatInt(result.Int(), 10)
		} else {
			got = strconv.FormatUint(result.Uint(), 10)
		}
		if result.Type() != target || result.Kind() != target.Kind() || got != expected ||
			result.CanAddr() || result.CanSet() || result.CanInterface() != (ro == 0) || flags != wantFlags {
			t.Fatalf("mode=%d target=%v bits=%#x: got %s with type=%v flags=%#x, want %s flags=%#x",
				mode, target, bits, got, result.Type(), flags, expected, wantFlags)
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d|%d %d %s\n",
			id, ro, target.Kind(), target.Size(), bits, id, flags, got)
	}
	for _, bits := range []uint64{
		0, 1, 2, 0x7e, 0x7f, 0x80, 0x81, 0xfe, 0xff, 0x100, 0x101,
		0x7ffe, 0x7fff, 0x8000, 0x8001, 0xffff, 0x10000, 0x10001,
		0x7ffffffe, 0x7fffffff, 0x80000000, 0x80000001, 0xffffffff, 0x100000000,
		0x100000001, math.MaxInt64 - 1, math.MaxInt64, 1 << 63, 1<<63 + 1,
		math.MaxUint64 - 1, math.MaxUint64, 0xa5a5a5a5a5a5a5a5,
	} {
		for mode := range shapes {
			for id := range targets {
				record(bits, mode, id)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for profile := range 17000 {
			bits := random.Uint64()
			if profile%2 == 0 {
				bits >>= uint(random.IntN(63))
			}
			record(bits, random.IntN(len(shapes)), random.IntN(len(targets)))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_MAKE_INT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
