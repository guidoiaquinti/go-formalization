package main

import (
	"bytes"
	"cmp"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func encode(s string) string {
	if s == "" {
		return "-"
	}
	parts := make([]string, len(s))
	for i := range len(s) {
		parts[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(parts, ",")
}

// Sorting an IEEE non-NaN by its sign and magnitude is equivalent to
// unsigned ordering on the transformed word, with signed zero collapsed.
func key(bits, sign, infinity uint64) uint64 {
	mag := bits & (sign - 1)
	switch {
	case mag > infinity:
		return 0
	case mag == 0:
		return sign
	case bits&sign != 0:
		return sign - 1 - mag
	default:
		return sign + mag
	}
}

func main() {
	var input strings.Builder
	var expected []string
	add := func(row string, got, want bool) {
		if got != want {
			log.Fatalf("%s Go=%t want=%t", row, got, want)
		}
		fmt.Fprintln(&input, row)
		expected = append(expected, strconv.FormatBool(want))
	}
	integer := func(x, y int64) {
		add(fmt.Sprintf("i %d %d", x, y), cmp.Less(x, y), x < y)
	}
	f64 := func(a, b uint64) {
		add(fmt.Sprintf("f64 %d %d", a, b), cmp.Less(math.Float64frombits(a), math.Float64frombits(b)), key(a, 1<<63, 0x7ff0000000000000) < key(b, 1<<63, 0x7ff0000000000000))
	}
	f32 := func(a, b uint64) {
		add(fmt.Sprintf("f32 %d %d", a, b), cmp.Less(math.Float32frombits(uint32(a)), math.Float32frombits(uint32(b))), key(a, 1<<31, 0x7f800000) < key(b, 1<<31, 0x7f800000))
	}
	for a := range 256 {
		for b := range 256 {
			integer(int64(int8(a)), int64(int8(b)))
		}
	}
	edge64 := []uint64{0, 1, 1 << 63, 1<<63 + 1, 0x7ff0000000000000, 0x7ff0000000000001, 0xfff0000000000000, 0xfff8000000000000}
	edge32 := []uint64{0, 1, 1 << 31, 1<<31 + 1, 0x7f800000, 0x7f800001, 0xff800000, 0xffc00000}
	for i := range edge64 {
		for j := range edge64 {
			f32(edge32[i], edge32[j])
			f64(edge64[i], edge64[j])
		}
	}
	type name string
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			a, b := rng.Uint64(), rng.Uint64()
			if i%4 == 0 {
				b = a
			}
			integer(int64(a), int64(b))
			add(fmt.Sprintf("i %d %d", a, b), cmp.Less(a, b), a < b)
			f64(a, b)
			f32(uint64(uint32(a)), uint64(uint32(b)))
			x, y := string([]byte{byte(a), byte(a >> 8)}), string([]byte{byte(b), byte(b >> 8)})
			if i%4 == 1 {
				y = x + y
			}
			add(fmt.Sprintf("s %s %s", encode(x), encode(y)), cmp.Less(name(x), name(y)), bytes.Compare([]byte(x), []byte(y)) < 0)
		}
	}
	for i, got := range check.LeanRows("godiff-cmp-less", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean=%q want=%q", i, got, expected[i])
		}
	}
	fmt.Printf("cmp.Less: %d comparisons agreed\n", len(expected))
}
