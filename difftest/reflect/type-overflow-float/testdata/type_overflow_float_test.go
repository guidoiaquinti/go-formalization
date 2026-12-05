package reflect_test

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
)

type narrowOverflowFloat float32
type wideOverflowFloat float64

func TestGoLeanRtypeOverflowFloat(t *testing.T) {
	var rows strings.Builder
	floats := []struct {
		descriptor reflect.Type
		width      int
	}{
		{reflect.TypeFor[float32](), 32}, {reflect.TypeFor[float64](), 64},
		{reflect.TypeFor[narrowOverflowFloat](), 32}, {reflect.TypeFor[wideOverflowFloat](), 64},
	}
	emit := func(descriptor reflect.Type, width int, bits uint64) {
		t.Helper()
		x := math.Float64frombits(bits)
		got := reflect.GoLeanRtypeOverflowFloat(descriptor, x)
		want := width == 32 && !math.IsInf(x, 0) && math.Abs(x) > math.MaxFloat32
		if got != want {
			t.Fatalf("%v.OverflowFloat(bits=%#x) = %t, want %t", descriptor, bits, got, want)
		}
		fmt.Fprintf(&rows, "1 %d %d|%t\n", width, bits, got)
	}
	boundary := math.Float64bits(math.MaxFloat32)
	maxFinite := math.Float64bits(math.MaxFloat64)
	specials := []uint64{0, 1, 1<<52 - 1, 1 << 52, boundary - 1, boundary, boundary + 1,
		maxFinite - 1, maxFinite, maxFinite + 1, maxFinite + 2, maxFinite + 1 + (1 << 51), 1<<63 - 1}
	for _, c := range floats {
		for _, value := range specials {
			emit(c.descriptor, c.width, value)
			emit(c.descriptor, c.width, value|1<<63)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			c := floats[rng.IntN(len(floats))]
			bits := rng.Uint64()
			if i%3 == 1 {
				bits = boundary - 16 + rng.Uint64N(33) | (bits & (1 << 63))
			} else if i%3 == 2 {
				bits = maxFinite - 8 + rng.Uint64N(17) | (bits & (1 << 63))
			}
			emit(c.descriptor, c.width, bits)
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[uint](), reflect.TypeFor[complex64](),
		reflect.TypeFor[string](), reflect.TypeFor[*float64](), reflect.TypeFor[[]float32](),
		reflect.TypeFor[struct{ Number float64 }](), reflect.TypeFor[interface{ String() string }](),
	} {
		for _, bits := range []uint64{0, boundary + 1, maxFinite + 2} {
			raised := func() (raised any) {
				defer func() { raised = recover() }()
				reflect.GoLeanRtypeOverflowFloat(typ, math.Float64frombits(bits))
				return nil
			}()
			want := "reflect: OverflowFloat of non-float type " + typ.String()
			if raised != want {
				t.Fatalf("%v.OverflowFloat(%#x): panic = %v, want %q", typ, bits, raised, want)
			}
			fmt.Fprintf(&rows, "0 %d", bits)
			for _, point := range typ.String() {
				fmt.Fprintf(&rows, " %d", point)
			}
			fmt.Fprintf(&rows, "|!%s\n", want)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_TYPE_OVERFLOW_FLOAT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
