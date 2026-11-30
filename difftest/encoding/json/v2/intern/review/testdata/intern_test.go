package json

import (
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

func TestGoLeanInternIndependent(t *testing.T) {
	for _, r := range []struct {
		lo, hi, want uint32
	}{
		{0, 0, 4288251952},
		{1, 0, 3195255996},
		{0, 1, 945732795},
		{4294967295, 2147483648, 881090863},
		{19088743, 2309737967, 3528197697},
		{2309737967, 19088743, 3997020113},
	} {
		if got := hash64(r.lo, r.hi); got != r.want {
			t.Fatalf("hash words (%#x,%#x): got %d, want %d", r.lo, r.hi, got, r.want)
		}
	}
	var cache stringCache
	for i := range cache {
		cache[i] = "preserved " + strconv.Itoa(i)
	}
	for _, r := range []struct {
		input string
		slot  int
	}{
		{"ab", 225}, {"ABC", 81}, {"ABCD", 162}, {"ABCDEFG", 127}, {"ABCDEFGH", 0},
		{"ABCDEFGH-X-12345678", 238}, {"ABCDEFGH-Y-12345678", 238},
		{strings.Repeat("a", 256), 0}, {strings.Repeat("a", 257), -1}, {"\xff", -1},
	} {
		previous := cache
		input := []byte(r.input)
		got := makeString(&cache, input)
		clear(input)
		if got != r.input {
			t.Fatalf("output changed with cleared source for length %d", len(input))
		}
		for i, old := range previous {
			if i == r.slot {
				if cache[i] != r.input || unsafe.StringData(cache[i]) != unsafe.StringData(got) ||
					unsafe.StringData(old) == unsafe.StringData(got) {
					t.Fatalf("slot %d did not store the returned replacement", i)
				}
			} else if cache[i] != old || unsafe.StringData(cache[i]) != unsafe.StringData(old) {
				t.Fatalf("unselected slot %d changed", i)
			}
		}
		if r.slot >= 0 {
			beforeHit := cache
			hit := makeString(&cache, []byte(r.input))
			if unsafe.StringData(hit) != unsafe.StringData(got) || cache != beforeHit {
				t.Fatalf("cache hit at %d did not reuse the existing string", r.slot)
			}
		}
	}
	input := []byte("without a cache")
	got := makeString(nil, input)
	clear(input)
	if got != "without a cache" {
		t.Fatal("uncached result changed after the input was cleared")
	}
}
