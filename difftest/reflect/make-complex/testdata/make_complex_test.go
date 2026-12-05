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

type leanMakeComplexSource int
type leanMakeComplex64 complex64
type leanMakeComplex128 complex128

func TestGoLeanMakeComplex(t *testing.T) {
	targets := []reflect.Type{reflect.TypeFor[complex64](), reflect.TypeFor[leanMakeComplex64](),
		reflect.TypeFor[complex128](), reflect.TypeFor[leanMakeComplex128]()}
	shapes := []reflect.Value{
		reflect.ValueOf(1), reflect.ValueOf(new(int)).Elem(),
		reflect.ValueOf(&struct{ hidden int }{1}).Elem().Field(0),
		reflect.ValueOf(&struct{ leanMakeComplexSource }{1}).Elem().Field(0),
	}
	var rows strings.Builder
	record := func(re, im uint64, mode, id int) {
		t.Helper()
		target := targets[id]
		result, flags, stored := reflect.GoLeanMakeComplex(shapes[mode], re, im, target)
		ro, permission := 0, uint(0)
		if mode >= 2 {
			ro, permission = 1, 32
		}
		wantFlags := uint(target.Kind()) + 128 + permission
		if result.Type() != target || result.Kind() != target.Kind() || result.CanAddr() ||
			result.CanSet() || result.CanInterface() != (ro == 0) || flags != wantFlags {
			t.Fatalf("mode=%d target=%v: got type=%v flags=%#x, want flags=%#x",
				mode, target, result.Type(), flags, wantFlags)
		}
		got := result.Complex()
		read := [2]float64{real(got), imag(got)}
		var observed [2]string
		for i, bits := range [2]uint64{re, im} {
			value := math.Float64frombits(bits)
			want := bits
			observed[i] = strconv.FormatUint(stored[i], 10)
			matches := stored[i] == want
			if target.Kind() == reflect.Complex64 {
				narrowed := float32(value)
				want = uint64(math.Float32bits(narrowed))
				if math.IsNaN(value) {
					observed[i] = "NaN"
					matches = math.IsNaN(float64(math.Float32frombits(uint32(stored[i]))))
				} else {
					matches = stored[i] == want
				}
				value = float64(narrowed)
			}
			if !matches {
				t.Fatalf("mode=%d target=%v input=(%#x,%#x): component %d got %#x, want %#x",
					mode, target, re, im, i, stored[i], want)
			}
			if math.IsNaN(value) {
				if !math.IsNaN(read[i]) {
					t.Fatalf("component %d lost NaN during public readback", i)
				}
			} else if math.Float64bits(read[i]) != math.Float64bits(value) {
				t.Fatalf("component %d read as %#x, want %#x", i, math.Float64bits(read[i]), math.Float64bits(value))
			}
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d|%d %d %s %s\n",
			id, ro, target.Size(), re, im, id, flags, observed[0], observed[1])
	}
	boundaries := []uint64{
		0, 0x8000000000000000, 1, 0x8000000000000001, 0x0010000000000000, 0x8010000000000000,
		0x368fffffffffffff, 0x3690000000000000, 0x3690000000000001, 0xb690000000000000,
		0x36a0000000000000, 0x380fffffc0000000, 0x380fffffe0000000, 0x3810000000000000,
		0x3ff000000fffffff, 0x3ff0000010000000, 0x3ff0000010000001, 0x3ff0000030000000,
		0xbff0000010000000, 0x47efffffe0000000, 0x47efffffefffffff, 0x47effffff0000000,
		0xc7effffff0000000, 0x7fefffffffffffff, 0xffefffffffffffff, 0x7ff0000000000000,
		0xfff0000000000000, 0x7ff0000000000001, 0xfff0000000000001, 0x7ff8000000000000,
		0x7ff8000000000001, 0xfff8000000000001,
	}
	for _, re := range boundaries {
		for _, im := range boundaries {
			for mode := range shapes {
				for id := range targets {
					record(re, im, mode, id)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for profile := range 17000 {
			re, im := random.Uint64(), random.Uint64()
			switch profile % 3 {
			case 1:
				re = (re & 0x800fffffffffffff) | (uint64(870+random.IntN(284)) << 52)
				im = (im & 0x800fffffffffffff) | (uint64(870+random.IntN(284)) << 52)
			case 2:
				re |= 0x7ff0000000000000
			}
			record(re, im, random.IntN(len(shapes)), random.IntN(len(targets)))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_MAKE_COMPLEX"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
