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

func TestGoLeanRandSeed(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_RAND_SEED_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(kind int, seed, value int64, remaining int8) {
		result, err := rand.GoLeanObserveRandSeed(kind, seed, value, remaining)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(out, "%d %d %d %d~%s\n", kind, seed, value, remaining, result)

	}
	for i, seed := range []int64{0, 1, -1, math.MinInt64, math.MaxInt64, 2147483647, -2147483647} {
		for kind := range 6 {
			emit(kind, seed, ^seed, int8(i))
		}
	}
	emit(2, 1, -1, math.MinInt8)
	emit(3, -1, 0, math.MaxInt8)
	emit(4, 0, 39, math.MinInt8)
	for _, seed := range []uint64{17, 2718, 65537} {
		random := randv2.New(randv2.NewPCG(seed, 0))
		for range 20000 {
			emit(random.IntN(6), int64(random.Uint64()), int64(random.Uint64()), int8(random.Uint64()))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
