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

type narrowOverflowComplex complex64
type wideOverflowComplex complex128

func TestGoLeanRtypeOverflowComplex(t *testing.T) {
	var rows strings.Builder
	descriptors := []struct {
		descriptor reflect.Type
		width      int
	}{
		{reflect.TypeFor[complex64](), 64}, {reflect.TypeFor[complex128](), 128},
		{reflect.TypeFor[narrowOverflowComplex](), 64}, {reflect.TypeFor[wideOverflowComplex](), 128},
	}
	component := func(x float64) bool {
		return !math.IsInf(x, 0) && math.Abs(x) > math.MaxFloat32
	}
	emit := func(descriptor reflect.Type, width int, realBits, imagBits uint64) {
		t.Helper()
		r, i := math.Float64frombits(realBits), math.Float64frombits(imagBits)
		got := reflect.GoLeanRtypeOverflowComplex(descriptor, complex(r, i))
		want := width == 64 && (component(r) || component(i))
		if got != want {
			t.Fatalf("%v.OverflowComplex(%#x,%#x) = %t, want %t", descriptor, realBits, imagBits, got, want)
		}
		fmt.Fprintf(&rows, "1 %d %d %d|%t\n", width, realBits, imagBits, got)
	}
	boundary := math.Float64bits(math.MaxFloat32)
	maxFinite := math.Float64bits(math.MaxFloat64)
	sign := uint64(1) << 63
	fixed := []uint64{0, sign, 1, 1<<52 - 1, boundary - 1, boundary, boundary + 1,
		sign | boundary, sign | (boundary + 1), maxFinite, sign | maxFinite, maxFinite + 1,
		sign | (maxFinite + 1), maxFinite + 2, sign | (maxFinite + 1 + (1 << 51)), 1<<63 - 1}
	for _, c := range descriptors {
		for _, r := range fixed {
			for _, i := range fixed {
				emit(c.descriptor, c.width, r, i)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			c := descriptors[rng.IntN(len(descriptors))]
			r, imaginary := rng.Uint64(), rng.Uint64()
			edge := boundary - 16 + rng.Uint64N(33)
			special := maxFinite - 8 + rng.Uint64N(17)
			switch i % 4 {
			case 1:
				r = edge | (r & sign)
			case 2:
				imaginary = edge | (imaginary & sign)
			case 3:
				r, imaginary = special|(r&sign), edge|(imaginary&sign)
			}
			emit(c.descriptor, c.width, r, imaginary)
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[uint](), reflect.TypeFor[float32](),
		reflect.TypeFor[string](), reflect.TypeFor[*complex128](), reflect.TypeFor[[]complex64](),
		reflect.TypeFor[struct{ Number complex128 }](), reflect.TypeFor[interface{ String() string }](),
	} {
		for _, bits := range []uint64{0, boundary + 1, maxFinite + 2} {
			raised := func() (raised any) {
				defer func() { raised = recover() }()
				reflect.GoLeanRtypeOverflowComplex(typ, complex(0, math.Float64frombits(bits)))
				return nil
			}()
			want := "reflect: OverflowComplex of non-complex type " + typ.String()
			if raised != want {
				t.Fatalf("%v.OverflowComplex(0,%#x): panic = %v, want %q", typ, bits, raised, want)
			}
			fmt.Fprintf(&rows, "0 0 %d", bits)
			for _, point := range typ.String() {
				fmt.Fprintf(&rows, " %d", point)
			}
			fmt.Fprintf(&rows, "|!%s\n", want)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_TYPE_OVERFLOW_COMPLEX"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
