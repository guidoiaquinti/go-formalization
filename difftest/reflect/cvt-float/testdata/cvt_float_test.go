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

type leanCvtFloat32 float32
type leanCvtFloat64 float64

func floatConversionSource(wide bool, bits uint64, mode int) reflect.Value {
	var builtin, named reflect.Value
	if wide {
		z := math.Float64frombits(bits)
		switch mode {
		case 4:
			return reflect.ValueOf(&struct{ hidden float64 }{z}).Elem().Field(0)
		case 5:
			return reflect.ValueOf(&struct{ leanCvtFloat64 }{leanCvtFloat64(z)}).Elem().Field(0)
		}
		builtin, named = reflect.ValueOf(z), reflect.ValueOf(leanCvtFloat64(z))
	} else {
		z := math.Float32frombits(uint32(bits))
		switch mode {
		case 4:
			return reflect.ValueOf(&struct{ hidden float32 }{z}).Elem().Field(0)
		case 5:
			return reflect.ValueOf(&struct{ leanCvtFloat32 }{leanCvtFloat32(z)}).Elem().Field(0)
		}
		builtin, named = reflect.ValueOf(z), reflect.ValueOf(leanCvtFloat32(z))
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

func TestGoLeanCvtFloat(t *testing.T) {
	targets := []reflect.Type{reflect.TypeFor[float32](), reflect.TypeFor[leanCvtFloat32](),
		reflect.TypeFor[float64](), reflect.TypeFor[leanCvtFloat64]()}
	var rows strings.Builder
	record := func(wide bool, bits uint64, mode, id int) {
		t.Helper()
		source := floatConversionSource(wide, bits, mode)
		target := targets[id]
		result, flags, stored := reflect.GoLeanCvtFloat(source, target)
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

		want := bits
		classify := false
		narrow := target.Kind() == reflect.Float32
		switch {
		case !wide && !narrow:
			z := float64(math.Float32frombits(uint32(bits)))
			want, classify = math.Float64bits(z), math.IsNaN(z)
		case wide && narrow:
			z := math.Float64frombits(bits)
			want, classify = uint64(math.Float32bits(float32(z))), math.IsNaN(z)
		}
		observed := strconv.FormatUint(stored, 10)
		if classify {
			isNaN := math.IsNaN(math.Float64frombits(stored))
			if narrow {
				isNaN = math.IsNaN(float64(math.Float32frombits(uint32(stored))))
			}
			if !isNaN {
				t.Fatalf("input word %#x lost NaN in %v", bits, target)
			}
			observed = "NaN"
		} else if stored != want {
			t.Fatalf("input word %#x stored %#x in %v, want %#x", bits, stored, target, want)
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d|%d %d %s\n",
			id, ro, source.Kind(), target.Size(), bits, id, flags, observed)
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
		for _, bits := range words {
			for mode := range 6 {
				for id := range targets {
					record(width == 1, bits, mode, id)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for profile := range 17000 {
			wide := profile%2 != 0
			bits := random.Uint64()
			if wide {
				if profile%3 == 0 {
					bits = (bits & 0x800fffffffffffff) | (uint64(870+random.IntN(284)) << 52)
				}
			} else {
				bits = uint64(uint32(bits))
				if profile%3 == 0 {
					bits |= 0x7f800000
				}
			}
			record(wide, bits, random.IntN(6), random.IntN(len(targets)))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_CVT_FLOAT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
