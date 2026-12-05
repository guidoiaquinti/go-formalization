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

func TestGoLeanPrivateRead(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_RAND_PRIVATE_READ_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(f)
	type profile struct {
		kind  int
		seed  int64
		pos   int8
		value int64
		size  int
		prior byte
		words []int64
	}
	emit := func(row profile) {
		t.Helper()
		view, err := rand.GoLeanPrivateRead(row.kind, row.seed, row.pos, row.value, row.size, row.prior, row.words)
		if err != nil {
			t.Fatalf("profile %+v: %v", row, err)
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d", row.kind, row.seed, row.pos, row.value, row.size, row.prior)
		for _, word := range row.words {
			fmt.Fprintf(out, " %d", word)
		}
		fmt.Fprintf(out, "~%s\n", view)
	}
	for _, fixed := range []profile{
		{0, 0, 1, 0x7f, 0, 128, nil},
		{0, 0, 0, 0, 7, 255, []int64{0x7f07060504030201}},
		{0, 0, 0, 0, 8, 255, []int64{0x7f07060504030201, 0x11}},
		{0, 0, 2, -32769, 4, 195, nil},
		{0, 0, 0, 0, 8, 195, []int64{math.MinInt64}},
		{1, 0, 0, 0, 15, 195, nil},
		{1, math.MinInt64, 3, 0x000102, 17, 195, nil},
		{2, 0, 0, 22, 1, 128, nil},
		{2, 0, 2, 22, 2, 128, nil},
		{3, 0, 2, 22, 3, 128, nil},
		{4, 0, 0, 22, 0, 128, nil},
		{5, 0, 0, 22, 0, 128, nil},
	} {
		emit(fixed)
	}
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := randv2.New(randv2.NewPCG(seed, 0))
		for range 20000 {
			kind := rng.IntN(10)
			if kind >= 6 {
				kind = 0
			}
			var words []int64
			if kind == 0 {
				words = make([]int64, rng.IntN(7))
				for i := range words {
					words[i] = int64(rng.Uint64())
				}
			}
			emit(profile{kind, int64(rng.Uint64()), int8(rng.IntN(8)), int64(rng.Uint64()),
				rng.IntN(29), byte(rng.Uint32()), words})
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
