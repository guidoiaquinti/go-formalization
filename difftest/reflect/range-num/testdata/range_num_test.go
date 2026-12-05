package reflect_test

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
)

type narrowSigned int8
type narrowUnsigned uint8
type wideSigned int64

func checkRangeNum[T reflect.GoLeanRangeInteger, N reflect.GoLeanRangeBound](
	t *testing.T, rows *bufio.Writer, value N, budget int, target reflect.Type, builtinID, targetID int,
) {
	t.Helper()
	builtin := reflect.TypeFor[T]()
	signed := builtin.Kind() >= reflect.Int && builtin.Kind() <= reflect.Int64
	signFlag, namedFlag := 0, 0
	if signed {
		signFlag = 1
	}
	wantType, wantID := builtin, builtinID
	if target.PkgPath() != "" {
		namedFlag, wantType, wantID = 1, target, targetID
	}
	var rendered []string
	var oracle []T
	bound := T(value)
	for i := 0; i <= budget && T(i) < bound; i++ {
		oracle = append(oracle, T(i))
	}
	reflect.GoLeanRangeNum[T](value, target)(func(v reflect.Value) bool {
		i := len(rendered)
		if i >= len(oracle) || v.Type() != wantType || v.CanAddr() || v.CanSet() {
			t.Fatalf("bound=%v target=%v: incorrect element %d of type %v", value, target, i, v.Type())
		}
		var number T
		if signed {
			number = T(v.Int())
		} else {
			number = T(v.Uint())
		}
		if number != oracle[i] {
			t.Fatalf("bound=%v: element %d = %v, want %v", value, i, number, oracle[i])
		}
		rendered = append(rendered, fmt.Sprintf("%d:%d", wantID, number))
		return len(rendered) <= budget
	})
	if len(rendered) != len(oracle) {
		t.Fatalf("bound=%v: yielded %d, want %d", value, len(rendered), len(oracle))
	}
	fmt.Fprintf(rows, "%d %d %d %d %d %d %d||%s\n", builtin.Bits(), signFlag, value, budget, builtinID, targetID, namedFlag,
		strings.Join(rendered, ","))
}

func compareTarget[T reflect.GoLeanRangeInteger](t *testing.T, rows *bufio.Writer, target reflect.Type, builtinID, targetID int) {
	t.Helper()
	for _, budget := range []int{0, 1, 2, 4, 8} {
		for _, bound := range []int64{
			math.MinInt64, -65535, -65534, -257, -256, -255, -129, -128, -1, 0, 1, 3, 7, 127, 128, 255, 256, 257, 32768, math.MaxInt64,
		} {
			checkRangeNum[T](t, rows, bound, budget, target, builtinID, targetID)
		}
		for _, bound := range []uint64{
			0, 1, 2, 7, 127, 128, 255, 256, 257, 32767, 32768, 65535, 65536, 1 << 31, 1 << 32, 1<<63 - 1, 1 << 63, math.MaxUint64,
		} {
			checkRangeNum[T](t, rows, bound, budget, target, builtinID, targetID)
		}
	}
}

func TestGoLeanReflectRangeNum(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_REFLECT_RANGE_NUM"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	compareTarget[int](t, rows, reflect.TypeFor[int](), 1, 1)
	compareTarget[int8](t, rows, reflect.TypeFor[int8](), 2, 2)
	compareTarget[int16](t, rows, reflect.TypeFor[int16](), 3, 3)
	compareTarget[int32](t, rows, reflect.TypeFor[int32](), 4, 4)
	compareTarget[int64](t, rows, reflect.TypeFor[int64](), 5, 5)
	compareTarget[uint](t, rows, reflect.TypeFor[uint](), 6, 6)
	compareTarget[uint8](t, rows, reflect.TypeFor[uint8](), 7, 7)
	compareTarget[uint16](t, rows, reflect.TypeFor[uint16](), 8, 8)
	compareTarget[uint32](t, rows, reflect.TypeFor[uint32](), 9, 9)
	compareTarget[uint64](t, rows, reflect.TypeFor[uint64](), 10, 10)
	compareTarget[uintptr](t, rows, reflect.TypeFor[uintptr](), 11, 11)
	compareTarget[int8](t, rows, reflect.TypeFor[narrowSigned](), 2, 12)
	compareTarget[uint8](t, rows, reflect.TypeFor[narrowUnsigned](), 7, 13)
	compareTarget[int64](t, rows, reflect.TypeFor[wideSigned](), 5, 14)
	compareTarget[int8](t, rows, reflect.TypeFor[int16](), 2, 3)
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
