package reflect_test

import (
	"fmt"
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type leanMakeRunesSource int
type leanMakeRune int32
type leanMakeNamedRunes []rune
type leanMakeNamedRuneSlice []leanMakeRune

func TestGoLeanMakeRunes(t *testing.T) {
	targets := []reflect.Type{reflect.TypeFor[[]rune](), reflect.TypeFor[leanMakeNamedRunes](),
		reflect.TypeFor[[]leanMakeRune](), reflect.TypeFor[leanMakeNamedRuneSlice]()}
	shapes := []reflect.Value{
		reflect.ValueOf(1), reflect.ValueOf(new(int)).Elem(),
		reflect.ValueOf(&struct{ hidden int }{1}).Elem().Field(0),
		reflect.ValueOf(&struct{ leanMakeRunesSource }{1}).Elem().Field(0),
	}
	payloads := [][]rune{{}, []rune("Aé節🙂"), {-1, 0, 0xd800, 0x110000}, []rune(strings.Repeat("aé🙂", 40))}
	for _, r := range []rune{
		math.MinInt32, -2, -1, 0, 1, 0x7e, 0x7f, 0x80, 0x81, 0x7fe, 0x7ff, 0x800,
		0xd7ff, 0xd800, 0xdbff, 0xdc00, 0xdfff, 0xe000, 0xfffd, 0xffff, 0x10000,
		0x10001, 0x10fffe, 0x10ffff, 0x110000, math.MaxInt32,
	} {
		payloads = append(payloads, []rune{r}, []rune{'A', r, 'Z'})
	}
	read := func(value reflect.Value) []rune {
		runes := make([]rune, value.Len())
		for i := range runes {
			runes[i] = rune(value.Index(i).Int())
		}
		return runes
	}
	var rows strings.Builder
	record := func(payload []rune, nilSlice bool, offset, spare int) {
		t.Helper()
		for mode, source := range shapes {
			ro, wantFlags := 0, uint(151)
			if mode >= 2 {
				ro, wantFlags = 1, 183
			}
			for id, target := range targets {
				var backing, view []rune
				nilCode := 1
				if !nilSlice {
					nilCode = 0
					backing = slices.Repeat([]rune{-123}, offset+len(payload)+spare)
					copy(backing[offset:], payload)
					view = backing[offset : offset+len(payload)]
				}
				result, flags := reflect.GoLeanMakeRunes(source, view, target)
				if result.Type() != target || result.Kind() != reflect.Slice || result.IsNil() != nilSlice ||
					result.Len() != len(view) || result.Cap() != cap(view) || result.CanAddr() || result.CanSet() ||
					result.CanInterface() != (ro == 0) || flags != wantFlags || !slices.Equal(read(result), payload) {
					t.Fatalf("mode=%d target=%v payload=%v: got type=%v flags=%#x",
						mode, target, payload, result.Type(), flags)
				}
				if got := read(result.Slice(0, cap(view))); !slices.Equal(got, view[:cap(view)]) {
					t.Fatal("resliced result differs from the original backing range")
				}
				// Assign different abstract backing identities across native profiles.
				backingID := 1 + id + len(payload)%5
				fmt.Fprintf(&rows, "%d %d %d %d %d %d %d", id, ro, nilCode, backingID, offset, len(view), cap(view))
				for _, r := range backing {
					fmt.Fprint(&rows, " ", r)
				}
				fmt.Fprintf(&rows, "|%d %d %d %d %d", id, flags, nilCode, result.Len(), result.Cap())
				for _, r := range read(result) {
					fmt.Fprint(&rows, " ", r)
				}
				fmt.Fprint(&rows, ";")
				if len(view) > 0 {
					if view[0] == 0 {
						view[0] = -1
					} else {
						view[0] = 0
					}
					if result.Index(0).Int() != int64(view[0]) {
						t.Fatal("result did not observe a write to its source backing slice")
					}
				}
				for _, r := range read(result) {
					fmt.Fprint(&rows, " ", r)
				}
				fmt.Fprintln(&rows)
				if ro == 0 && len(view) > 0 {
					result.Index(0).SetInt(-99)
					if view[0] != -99 {
						t.Fatal("source slice did not observe a write through the result")
					}
				}
			}
		}
	}
	record(nil, true, 0, 0)
	for _, payload := range payloads {
		record(payload, false, 0, 0)
		record(payload, false, 0, 2)
		record(payload, false, 2, 2)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_MAKE_RUNES"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
