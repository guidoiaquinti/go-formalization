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

type leanCvtSigned int64
type leanCvtText string
type leanCvtOtherText string

func TestGoLeanCvtIntString(t *testing.T) {
	sources := []reflect.Type{reflect.TypeFor[int](), reflect.TypeFor[int8](), reflect.TypeFor[int16](),
		reflect.TypeFor[int32](), reflect.TypeFor[int64](), reflect.TypeFor[leanCvtSigned]()}
	targets := []reflect.Type{reflect.TypeFor[string](), reflect.TypeFor[leanCvtText](), reflect.TypeFor[leanCvtOtherText]()}
	var rows strings.Builder
	record := func(x int64, source, mode, target int) {
		t.Helper()
		var value reflect.Value
		var expectedReadOnly bool
		switch mode {
		case 0, 1:
			value = reflect.New(sources[source]).Elem()
			value.SetInt(x)
			if mode == 0 {
				value = reflect.ValueOf(value.Interface())
			}
		case 2:
			value = reflect.ValueOf(&struct{ hidden int64 }{x}).Elem().Field(0)
			expectedReadOnly = true
		case 3:
			value = reflect.ValueOf(&struct{ leanCvtSigned }{leanCvtSigned(x)}).Elem().Field(0)
			expectedReadOnly = true
		}
		x = value.Int()
		result, normalizedReadOnly := reflect.GoLeanCvtIntString(value, targets[target])
		want := "\uFFFD"
		if x >= 0 && x <= 0x10ffff && !(0xd800 <= x && x <= 0xdfff) {
			want = string(rune(x))
		}
		got := result.String()
		if got != want || result.Type() != targets[target] || result.Kind() != reflect.String ||
			result.CanInterface() == expectedReadOnly || result.CanAddr() || result.CanSet() {
			t.Fatalf("x=%d source=%d mode=%d target=%d: got %q with type=%v CanInterface=%t CanAddr=%t, want %q",
				x, source, mode, target, got, result.Type(), result.CanInterface(), result.CanAddr(), want)
		}
		if !normalizedReadOnly {
			t.Fatalf("x=%d mode=%d: output read-only flag did not normalize", x, mode)
		}
		readOnly := 0
		if expectedReadOnly {
			readOnly = 1
		}
		fmt.Fprintf(&rows, "%d %d %d|%d %d 0", x, target, readOnly, target, readOnly)
		for index := range len(got) {
			fmt.Fprint(&rows, " ", got[index])
		}
		fmt.Fprintln(&rows)
	}
	for _, x := range []int64{
		math.MinInt64, -1<<32 + 65, math.MinInt32 - 1, math.MinInt32, -1, 0, 1,
		0x7f, 0x80, 0x7ff, 0x800, 0xd7ff, 0xd800, 0xdbff, 0xdc00, 0xdfff, 0xe000,
		0xfffd, 0xffff, 0x10000, 0x10ffff, 0x110000, math.MaxInt32, math.MaxInt32 + 1,
		1<<32 + 65, math.MaxInt64,
	} {
		for source := range sources {
			for mode := range 4 {
				if mode >= 2 && source != 0 {
					continue
				}
				for target := range targets {
					record(x, source, mode, target)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			x := int64(random.Uint64())
			switch i % 4 {
			case 1:
				x = random.Int64N(0x110001)
			case 2:
				x = random.Int64N(0x110000) + (1 << 32)
			case 3:
				x = int64(int32(x))
			}
			record(x, random.IntN(len(sources)), random.IntN(4), random.IntN(len(targets)))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_CVT_INT_STRING"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
