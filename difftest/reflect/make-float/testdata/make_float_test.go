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

type leanMakeFloatSource int
type leanMakeBinary32 float32
type leanMakeBinary64 float64

func TestGoLeanMakeFloat(t *testing.T) {
	targets := []reflect.Type{reflect.TypeFor[float32](), reflect.TypeFor[leanMakeBinary32](),
		reflect.TypeFor[float64](), reflect.TypeFor[leanMakeBinary64]()}
	shapes := []reflect.Value{
		reflect.ValueOf(1), reflect.ValueOf(new(int)).Elem(),
		reflect.ValueOf(&struct{ hidden int }{1}).Elem().Field(0),
		reflect.ValueOf(&struct{ leanMakeFloatSource }{1}).Elem().Field(0),
	}
	var rows strings.Builder
	record := func(bits uint64, mode, id int) {
		t.Helper()
		target := targets[id]
		result, flags, stored := reflect.GoLeanMakeFloat(shapes[mode], bits, target)
		ro, permission := 0, uint(0)
		if mode >= 2 {
			ro, permission = 1, 32
		}
		wantFlags := uint(target.Kind()) + 128 + permission
		value := math.Float64frombits(bits)
		want := bits
		observed := strconv.FormatUint(stored, 10)
		matchesWord := stored == want
		if target.Kind() == reflect.Float32 {
			narrowed := float32(value)
			if math.IsNaN(value) {
				observed = "NaN"
				matchesWord = math.IsNaN(float64(math.Float32frombits(uint32(stored))))
			} else {
				want = uint64(math.Float32bits(narrowed))
				matchesWord = stored == want
			}
			value = float64(narrowed)
		}
		if result.Type() != target || result.Kind() != target.Kind() || !matchesWord ||
			result.CanAddr() || result.CanSet() || result.CanInterface() != (ro == 0) || flags != wantFlags {
			t.Fatalf("mode=%d target=%v word=%#x: stored %#x with type=%v flags=%#x, want %#x",
				mode, target, bits, stored, result.Type(), flags, want)
		}
		got := result.Float()
		if math.IsNaN(value) {
			if !math.IsNaN(got) {
				t.Fatalf("word %#x lost NaN classification when read", bits)
			}
		} else if math.Float64bits(got) != math.Float64bits(value) {
			t.Fatalf("word %#x read as %#x, want %#x", bits, math.Float64bits(got), math.Float64bits(value))
		}
		fmt.Fprintf(&rows, "%d %d %d %d|%d %d %s\n", id, ro, target.Size(), bits, id, flags, observed)
	}
	for _, bits := range []uint64{
		0, 0x8000000000000000, 1, 0x8000000000000001, 0x0010000000000000, 0x8010000000000000,
		0x368fffffffffffff, 0x3690000000000000, 0x3690000000000001, 0xb690000000000000,
		0x36a0000000000000, 0x380fffffc0000000, 0x380fffffe0000000, 0x3810000000000000,
		0x3ff000000fffffff, 0x3ff0000010000000, 0x3ff0000010000001, 0x3ff0000030000000,
		0xbff0000010000000, 0x47efffffe0000000, 0x47efffffefffffff, 0x47effffff0000000,
		0xc7effffff0000000, 0x7fefffffffffffff, 0xffefffffffffffff, 0x7ff0000000000000,
		0xfff0000000000000, 0x7ff0000000000001, 0xfff0000000000001, 0x7ff8000000000000,
		0x7ff8000000000001, 0xfff8000000000001,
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
			switch profile % 3 {
			case 1:
				bits = (bits & 0x800fffffffffffff) | (uint64(870+random.IntN(284)) << 52)
			case 2:
				bits |= 0x7ff0000000000000
			}
			record(bits, random.IntN(len(shapes)), random.IntN(len(targets)))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_MAKE_FLOAT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
