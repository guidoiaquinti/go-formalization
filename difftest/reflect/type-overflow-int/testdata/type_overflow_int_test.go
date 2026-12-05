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

type narrowOverflowInt int8
type wideOverflowInt int64
type nativeOverflowInt int

func TestGoLeanRtypeOverflowInt(t *testing.T) {
	var rows strings.Builder
	signed := []struct {
		descriptor reflect.Type
		width      int
	}{
		{reflect.TypeFor[int](), strconv.IntSize}, {reflect.TypeFor[int8](), 8},
		{reflect.TypeFor[int16](), 16}, {reflect.TypeFor[int32](), 32}, {reflect.TypeFor[int64](), 64},
		{reflect.TypeFor[narrowOverflowInt](), 8}, {reflect.TypeFor[wideOverflowInt](), 64},
		{reflect.TypeFor[nativeOverflowInt](), strconv.IntSize},
	}
	fits := func(width int, x int64) bool {
		if width == 64 {
			return true
		}
		limit := int64(1) << (width - 1)
		return -limit <= x && x < limit
	}
	emit := func(descriptor reflect.Type, width int, x int64) {
		t.Helper()
		got := reflect.GoLeanRtypeOverflowInt(descriptor, x)
		if want := !fits(width, x); got != want {
			t.Fatalf("%v.OverflowInt(%d) = %t, want %t", descriptor, x, got, want)
		}
		fmt.Fprintf(&rows, "1 %d %d|%t\n", width, x, got)
	}
	for _, c := range signed {
		for _, x := range []int64{math.MinInt64, math.MinInt64 + 1, -1, 0, 1, math.MaxInt64 - 1, math.MaxInt64} {
			emit(c.descriptor, c.width, x)
		}
		if c.width < 64 {
			limit := int64(1) << (c.width - 1)
			for _, x := range []int64{-limit - 2, -limit - 1, -limit, -limit + 1, limit - 2, limit - 1, limit, limit + 1} {
				emit(c.descriptor, c.width, x)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			c := signed[rng.IntN(len(signed))]
			x := int64(rng.Uint64())
			if c.width < 64 && i%3 != 0 {
				limit := int64(1) << (c.width - 1)
				if i%3 == 1 {
					x = rng.Int64N(2*limit) - limit
				} else {
					delta := rng.Int64N(17) - 8
					if rng.Uint64()&1 == 0 {
						x = limit + delta
					} else {
						x = -limit + delta
					}
				}
			}
			emit(c.descriptor, c.width, x)
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[uint](), reflect.TypeFor[uintptr](), reflect.TypeFor[float32](),
		reflect.TypeFor[string](), reflect.TypeFor[complex128](), reflect.TypeFor[*int](), reflect.TypeFor[[]int](),
		reflect.TypeFor[struct{ Number int }](), reflect.TypeFor[interface{ String() string }](),
	} {
		for _, x := range []int64{math.MinInt64, 0, math.MaxInt64} {
			raised := func() (raised any) {
				defer func() { raised = recover() }()
				reflect.GoLeanRtypeOverflowInt(typ, x)
				return nil
			}()
			want := "reflect: OverflowInt of non-int type " + typ.String()
			if raised != want {
				t.Fatalf("%v.OverflowInt(%d): panic = %v, want %q", typ, x, raised, want)
			}
			fmt.Fprintf(&rows, "0 %d", x)
			for _, point := range typ.String() {
				fmt.Fprintf(&rows, " %d", point)
			}
			fmt.Fprintf(&rows, "|!%s\n", want)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_TYPE_OVERFLOW_INT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
