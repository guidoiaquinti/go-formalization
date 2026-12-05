package fmtsort_test

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"fmt"
	"internal/fmtsort"
	"math"
	"math/rand"
	"os"
	"reflect"
	"testing"
)

func TestGoLeanFmtSortCompare(t *testing.T) {
	var rows bytes.Buffer
	type pair struct{ first, second int64 }
	key := func(kind int, first, second uint64) any {
		switch kind {
		case 0:
			return int64(first)
		case 1:
			return first
		case 2:
			return math.Float64frombits(first)
		case 3:
			return complex(math.Float64frombits(first), math.Float64frombits(second))
		case 4:
			return first != 0
		case 5:
			return string(binary.BigEndian.AppendUint64(nil, first))
		case 6:
			return [2]int64{int64(first), int64(second)}
		default:
			return pair{int64(first), int64(second)}
		}
	}
	observe := func(kind, other int, a, ax, b, bx uint64) {
		t.Helper()
		got := fmtsort.GoLeanCompare(reflect.ValueOf(key(kind, a, ax)), reflect.ValueOf(key(other, b, bx)))
		want := -1
		if kind == other {
			switch kind {
			case 0:
				want = cmp.Compare(int64(a), int64(b))
			case 1, 5:
				want = cmp.Compare(a, b)
			case 2, 3:
				want = cmp.Compare(math.Float64frombits(a), math.Float64frombits(b))
				if kind == 3 && want == 0 {
					want = cmp.Compare(math.Float64frombits(ax), math.Float64frombits(bx))
				}
			case 4:
				switch {
				case (a == 0) == (b == 0):
					want = 0
				case a != 0:
					want = 1
				}
			case 6, 7:
				want = cmp.Compare(int64(a), int64(b))
				if want == 0 {
					want = cmp.Compare(int64(ax), int64(bx))
				}
			}
		}
		if got != want {
			t.Fatalf("kind %d/%d, words %x %x / %x %x: got %d, want %d", kind, other, a, ax, b, bx, got, want)
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d %d|%d\n", kind, other, a, ax, b, bx, got)
	}
	nilable := [][2]reflect.Value{
		{reflect.ValueOf((chan int)(nil)), reflect.ValueOf(make(chan int))},
		{reflect.ValueOf((func())(nil)), reflect.ValueOf(func() {})},
		{reflect.ValueOf((map[int]int)(nil)), reflect.ValueOf(map[int]int{})},
		{reflect.ValueOf((*int)(nil)), reflect.ValueOf(new(int))},
		{reflect.ValueOf(([]int)(nil)), reflect.ValueOf([]int{})},
		{reflect.ValueOf(new(any)).Elem(), reflect.ValueOf(&[1]any{1}).Elem().Index(0)},
	}
	for i, values := range nilable {
		for a := range 2 {
			for b := range 2 {
				got, handled := fmtsort.GoLeanNilCompare(values[1-a], values[1-b])
				if got != b-a || handled != (a != 0 || b != 0) {
					t.Fatalf("nilable kind %d flags %d/%d: got (%d, %t)", i, a, b, got, handled)
				}
				fmt.Fprintf(&rows, "8 %d %d 0 %d 0|%d:%t\n", i, a, b, got, handled)
			}
		}
	}
	words := []uint64{0, 1, 1 << 63, 1<<63 - 1, ^uint64(0), math.Float64bits(math.Inf(1)),
		math.Float64bits(math.Inf(-1)), math.Float64bits(math.NaN())}
	for kind := range 8 {
		for _, a := range words {
			for _, b := range words {
				observe(kind, kind, a, b, b, a)
			}
		}
		for other := range 8 {
			observe(kind, other, 0, 1, 0, 2)
		}
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			kind := i % 8
			a, ax, b, bx := random.Uint64(), random.Uint64(), random.Uint64(), random.Uint64()
			if i%3 == 0 {
				b = a
			}
			if i%11 == 0 {
				a = 0
			}
			observe(kind, kind, a, ax, b, bx)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_FMTSORT_COMPARE_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
