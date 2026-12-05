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

func TestGoLeanNewSourcePrivate(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_RAND_NEW_SOURCE_PRIVATE_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(seed int64, index int) {
		tap, feed, cells, ok := rand.GoLeanNewSourcePrivateState(seed, index < 0)
		if !ok {
			t.Fatalf("seed %d: unexpected source type or reused source identity", seed)
		}
		fmt.Fprintf(out, "%d %d~%d,%d,%d:", seed, index, tap, feed, len(cells))
		if index < 0 {
			for i, cell := range cells {
				if i != 0 {
					fmt.Fprint(out, ",")
				}
				fmt.Fprint(out, uint64(cell))
			}
		} else {
			fmt.Fprintf(out, "%d,%d,%d", uint64(cells[0]), uint64(cells[index]), uint64(cells[len(cells)-1]))
		}
		fmt.Fprintln(out)
	}
	for _, seed := range []int64{
		math.MinInt64, math.MinInt64 + 1, -2147483648, -2147483647, -2147483646,
		-1, 0, 1, 89482311, 2147483646, 2147483647, 2147483648, math.MaxInt64,
	} {
		emit(seed, -1)
	}
	for _, seed := range []uint64{17, 2718, 65537} {
		random := randv2.New(randv2.NewPCG(seed, 0))
		for range 20000 {
			emit(int64(random.Uint64()), random.IntN(607))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
