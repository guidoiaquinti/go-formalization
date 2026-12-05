package rand_test

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	randv2 "math/rand/v2"
	"os"
	"testing"
)

func TestGoLeanRNGUint64(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_RAND_RNG_UINT64_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(f)
	type profile struct {
		tap, feed    int
		a, b, marker uint64
	}
	emit := func(c profile) {
		t.Helper()
		view, err := rand.GoLeanRNGUint64(c.tap, c.feed, c.a, c.b, c.marker)
		if err != nil {
			t.Fatalf("profile %+v: %v", c, err)
		}
		fmt.Fprintf(out, "%d %d %d %d %d~%s\n", c.tap, c.feed, c.a, c.b, c.marker, view)
	}
	for _, c := range []profile{
		{-1, 0, 0, 0, 0}, {0, 0, 9, math.MaxUint64, 13},
		{0, 334, math.MaxUint64, 1, 17}, {334, 0, math.MaxInt64, 1, 23},
		{1, 2, 1, 3, 5}, {2, 1, 7, 9, 11}, {1, 1, 1, 1 << 63, 13},
		{606, 606, 0, 11, 17}, {606, 1, 1 << 63, 1 << 63, 23},
		{0, 1, 0, 0, 29}, {1, 0, math.MaxUint64, math.MaxUint64, 31}, {605, 606, 983, 88, 42},
	} {
		emit(c)
	}
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := randv2.New(randv2.NewPCG(seed, 0))
		for range 20000 {
			emit(profile{rng.IntN(607), rng.IntN(607), rng.Uint64(), rng.Uint64(), rng.Uint64()})
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
