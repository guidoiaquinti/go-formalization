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

type leanMakeFloat32Source int
type leanMakeFloat32 float32
type leanMake浮点 float32

func TestGoLeanMakeFloat32(t *testing.T) {
	targets := []reflect.Type{reflect.TypeFor[float32](), reflect.TypeFor[leanMakeFloat32](),
		reflect.TypeFor[leanMake浮点]()}
	shapes := []reflect.Value{
		reflect.ValueOf(1), reflect.ValueOf(new(int)).Elem(),
		reflect.ValueOf(&struct{ hidden int }{1}).Elem().Field(0),
		reflect.ValueOf(&struct{ leanMakeFloat32Source }{1}).Elem().Field(0),
	}
	var rows strings.Builder
	record := func(bits uint32, mode, id int) {
		t.Helper()
		target := targets[id]
		result, flags, stored := reflect.GoLeanMakeFloat32(shapes[mode], bits, target)
		ro, wantFlags := 0, uint(141)
		if mode >= 2 {
			ro, wantFlags = 1, 173
		}
		if result.Type() != target || result.Kind() != reflect.Float32 || stored != bits ||
			result.CanAddr() || result.CanSet() || result.CanInterface() != (ro == 0) || flags != wantFlags {
			t.Fatalf("mode=%d target=%v word=%#x: stored %#x with type=%v flags=%#x",
				mode, target, bits, stored, result.Type(), flags)
		}
		want := float64(math.Float32frombits(bits))
		got := result.Float()
		if math.IsNaN(want) {
			if !math.IsNaN(got) {
				t.Fatalf("word %#x lost its NaN classification when read", bits)
			}
		} else if math.Float64bits(got) != math.Float64bits(want) {
			t.Fatalf("word %#x widened to %#x, want %#x", bits, math.Float64bits(got), math.Float64bits(want))
		}
		fmt.Fprintf(&rows, "%d %d %d|%d %d %d\n", id, ro, bits, id, flags, stored)
	}
	for _, bits := range []uint32{
		0, 0x80000000, 1, 0x80000001, 2, 0x80000002, 0x007ffffe, 0x007fffff,
		0x807fffff, 0x00800000, 0x80800000, 0x00800001, 0x3f7fffff, 0x3f800000,
		0x3f800001, 0xbf800000, 0x3f000000, 0xbf000000, 0x7f7fffff, 0xff7fffff,
		0x7f800000, 0xff800000, 0x7f800001, 0xff800001, 0x7fbfffff, 0xffbfffff,
		0x7fc00000, 0xffc00000, 0x7fc00001, 0xffc00001, 0x7fffffff, 0xffffffff,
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
			bits := random.Uint32()
			switch profile % 3 {
			case 1:
				bits &= 0x807fffff
			case 2:
				bits |= 0x7f800000
			}
			record(bits, random.IntN(len(shapes)), random.IntN(len(targets)))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_MAKE_FLOAT32"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
