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

type narrowOverflowUint uint8
type wideOverflowUint uint64
type nativeOverflowUint uintptr

func TestGoLeanRtypeOverflowUint(t *testing.T) {
	var rows strings.Builder
	unsigned := []struct {
		descriptor reflect.Type
		width      int
	}{
		{reflect.TypeFor[uint](), strconv.IntSize}, {reflect.TypeFor[uint8](), 8},
		{reflect.TypeFor[uint16](), 16}, {reflect.TypeFor[uint32](), 32}, {reflect.TypeFor[uint64](), 64},
		{reflect.TypeFor[uintptr](), strconv.IntSize}, {reflect.TypeFor[narrowOverflowUint](), 8},
		{reflect.TypeFor[wideOverflowUint](), 64}, {reflect.TypeFor[nativeOverflowUint](), strconv.IntSize},
	}
	emit := func(descriptor reflect.Type, width int, x uint64) {
		t.Helper()
		got := reflect.GoLeanRtypeOverflowUint(descriptor, x)
		want := width < 64 && x >= uint64(1)<<width
		if got != want {
			t.Fatalf("%v.OverflowUint(%d) = %t, want %t", descriptor, x, got, want)
		}
		fmt.Fprintf(&rows, "1 %d %d|%t\n", width, x, got)
	}
	for _, c := range unsigned {
		for _, x := range []uint64{0, 1, 1<<63 - 1, 1 << 63, 1<<63 + 1, math.MaxUint64 - 1, math.MaxUint64} {
			emit(c.descriptor, c.width, x)
		}
		if c.width < 64 {
			limit := uint64(1) << c.width
			for _, x := range []uint64{limit/2 - 1, limit / 2, limit - 2, limit - 1, limit, limit + 1, limit + 2} {
				emit(c.descriptor, c.width, x)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			c := unsigned[rng.IntN(len(unsigned))]
			x := rng.Uint64()
			if c.width < 64 && i%3 != 0 {
				limit := uint64(1) << c.width
				if i%3 == 1 {
					x = rng.Uint64N(limit)
				} else {
					x = limit - 8 + rng.Uint64N(17)
				}
			}
			emit(c.descriptor, c.width, x)
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[int8](), reflect.TypeFor[float32](),
		reflect.TypeFor[string](), reflect.TypeFor[complex128](), reflect.TypeFor[*uint](), reflect.TypeFor[[]uint](),
		reflect.TypeFor[struct{ Number uint }](), reflect.TypeFor[interface{ String() string }](),
	} {
		for _, x := range []uint64{0, 1 << 63, math.MaxUint64} {
			raised := func() (raised any) {
				defer func() { raised = recover() }()
				reflect.GoLeanRtypeOverflowUint(typ, x)
				return nil
			}()
			want := "reflect: OverflowUint of non-uint type " + typ.String()
			if raised != want {
				t.Fatalf("%v.OverflowUint(%d): panic = %v, want %q", typ, x, raised, want)
			}
			fmt.Fprintf(&rows, "0 %d", x)
			for _, point := range typ.String() {
				fmt.Fprintf(&rows, " %d", point)
			}
			fmt.Fprintf(&rows, "|!%s\n", want)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_TYPE_OVERFLOW_UINT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
