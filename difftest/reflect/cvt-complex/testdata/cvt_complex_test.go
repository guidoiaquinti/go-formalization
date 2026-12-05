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

type leanCvtComplex64 complex64
type leanCvtComplex128 complex128

func complexConversionSource(wide bool, re, im uint64, mode int) reflect.Value {
	var builtin, named reflect.Value
	if wide {
		z := complex(math.Float64frombits(re), math.Float64frombits(im))
		switch mode {
		case 4:
			return reflect.ValueOf(&struct{ hidden complex128 }{z}).Elem().Field(0)
		case 5:
			return reflect.ValueOf(&struct{ leanCvtComplex128 }{leanCvtComplex128(z)}).Elem().Field(0)
		}
		builtin, named = reflect.ValueOf(z), reflect.ValueOf(leanCvtComplex128(z))
	} else {
		z := complex(math.Float32frombits(uint32(re)), math.Float32frombits(uint32(im)))
		switch mode {
		case 4:
			return reflect.ValueOf(&struct{ hidden complex64 }{z}).Elem().Field(0)
		case 5:
			return reflect.ValueOf(&struct{ leanCvtComplex64 }{leanCvtComplex64(z)}).Elem().Field(0)
		}
		builtin, named = reflect.ValueOf(z), reflect.ValueOf(leanCvtComplex64(z))
	}
	value := builtin
	if mode%2 != 0 {
		value = named
	}
	if mode >= 2 {
		addressable := reflect.New(value.Type()).Elem()
		addressable.Set(value)
		value = addressable
	}
	return value
}

func TestGoLeanCvtComplex(t *testing.T) {
	targets := []reflect.Type{reflect.TypeFor[complex64](), reflect.TypeFor[leanCvtComplex64](),
		reflect.TypeFor[complex128](), reflect.TypeFor[leanCvtComplex128]()}
	var rows strings.Builder
	record := func(wide bool, re, im uint64, mode, id int) {
		t.Helper()
		source := complexConversionSource(wide, re, im, mode)
		target := targets[id]
		result, flags, stored := reflect.GoLeanCvtComplex(source, target)
		ro, permission := 0, uint(0)
		if mode >= 4 {
			ro, permission = 1, 32
		}
		wantFlags := uint(target.Kind()) + 128 + permission
		if result.Type() != target || result.Kind() != target.Kind() || result.CanAddr() ||
			result.CanSet() || result.CanInterface() != (ro == 0) || flags != wantFlags {
			t.Fatalf("mode=%d target=%v: got type=%v flags=%#x, want flags=%#x",
				mode, target, result.Type(), flags, wantFlags)
		}
		var observed [2]string
		for i, bits := range [2]uint64{re, im} {
			value := math.Float64frombits(bits)
			if !wide {
				value = float64(math.Float32frombits(uint32(bits)))
			}
			want := math.Float64bits(value)
			classify := math.IsNaN(value) && (!wide || target.Kind() == reflect.Complex64)
			isNaN := math.IsNaN(math.Float64frombits(stored[i]))
			if target.Kind() == reflect.Complex64 {
				want = uint64(math.Float32bits(float32(value)))
				isNaN = math.IsNaN(float64(math.Float32frombits(uint32(stored[i]))))
			}
			if classify {
				if !isNaN {
					t.Fatalf("input word %#x lost NaN in %v component %d", bits, target, i)
				}
				observed[i] = "NaN"
			} else {
				if stored[i] != want {
					t.Fatalf("input word %#x stored %#x in %v component %d, want %#x", bits, stored[i], target, i, want)
				}
				observed[i] = strconv.FormatUint(stored[i], 10)
			}
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d %d|%d %d %s %s\n",
			id, ro, source.Kind(), target.Size(), re, im, id, flags, observed[0], observed[1])
	}
	boundaries := [2][16]uint64{
		{0, 0x80000000, 1, 0x80000001, 0x007fffff, 0x00800000, 0x3f800000, 0x3f800001,
			0xbf800000, 0x7f7fffff, 0x7f800000, 0xff800000, 0x7f800001, 0xff800001, 0x7fc00001, 0xffc00001},
		{0, 0x8000000000000000, 1, 0x8000000000000001, 0x3690000000000001, 0xb690000000000000,
			0x3ff0000010000000, 0x3ff0000030000000, 0xbff0000030000000, 0x47effffff0000000,
			0x7ff0000000000000, 0xfff0000000000000, 0x7ff0000000000001, 0xfff0000000000001,
			0x7ff8000000000001, 0xfff8000000000001},
	}
	for width, words := range boundaries {
		for _, re := range words {
			for _, im := range words {
				for mode := range 6 {
					for id := range targets {
						record(width == 1, re, im, mode, id)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for profile := range 17000 {
			wide := profile%2 != 0
			re, im := random.Uint64(), random.Uint64()
			if wide {
				if profile%3 == 0 {
					re = (re & 0x800fffffffffffff) | (uint64(870+random.IntN(284)) << 52)
					im = (im & 0x800fffffffffffff) | (uint64(870+random.IntN(284)) << 52)
				}
			} else {
				re, im = uint64(uint32(re)), uint64(uint32(im))
			}
			record(wide, re, im, random.IntN(6), random.IntN(len(targets)))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_CVT_COMPLEX"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
