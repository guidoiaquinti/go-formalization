package cmp_test

import (
	"bufio"
	"cmp"

	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

func TestGoLeanIsNaN(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_CMP_NAN_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	record := func(kind string, word uint64, got, want bool) {
		t.Helper()
		if got != want {
			t.Fatalf("%s %#x Go=%t want=%t", kind, word, got, want)
		}
		fmt.Fprintf(w, "%s %d\t%t\n", kind, word, want)
	}
	f32 := func(bits uint32) {
		record("f32", uint64(bits), cmp.GoLeanIsNaN(math.Float32frombits(bits)), bits&0x7fffffff > 0x7f800000)
	}
	f64 := func(bits uint64) {
		record("f64", bits, cmp.GoLeanIsNaN(math.Float64frombits(bits)), bits&0x7fffffffffffffff > 0x7ff0000000000000)
	}
	for i := range 256 {
		record("i", uint64(i), cmp.GoLeanIsNaN(uint8(i)), false)
		record("i", uint64(i), cmp.GoLeanIsNaN(int8(i)), false)
		record("i", uint64(i), cmp.GoLeanIsNaN(string([]byte{byte(i)})), false)
	}
	for _, x := range []uint64{0, 1, 1 << 63, 0x7ff0000000000000, 0x7ff0000000000001, 0xfff0000000000000, 0xfff8000000000000} {
		f64(x)
	}
	for _, x := range []uint32{0, 1, 1 << 31, 0x7f800000, 0x7f800001, 0xff800000, 0xffc00000} {
		f32(x)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			x := rng.Uint64()
			f64(x)
			f32(uint32(x))
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
