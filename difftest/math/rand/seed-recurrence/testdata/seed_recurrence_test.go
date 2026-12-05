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

func TestGoLeanSeedRecurrence(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_RAND_SEED_RECURRENCE_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(seed int64, index int, input int32) {
		next := rand.GoLeanSeedRand(input)
		want := (int64(input) * 48271) % math.MaxInt32
		if want < 0 {
			want += math.MaxInt32
		}
		if int64(next) != want {
			t.Fatalf("seedrand(%d) = %d, want %d", input, next, want)
		}
		tap, feed, cells, panicked := rand.GoLeanReseedSource(seed, index >= -1)
		fmt.Fprintf(out, "%d %d %d~%d|", seed, index, input, next)
		if panicked {
			fmt.Fprintln(out, "panic")
			return
		}
		fmt.Fprintf(out, "%d,%d,%d:", tap, feed, len(cells))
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
	edges := []struct {
		seed int64
		word int32
	}{
		{math.MinInt64, math.MinInt32}, {math.MinInt64 + 1, -math.MaxInt32}, {-2147483648, -44489},
		{-2147483647, -44488}, {-2147483646, -44487}, {-1, -1}, {0, 0}, {1, 1},
		{89482311, 44487}, {2147483646, 44488}, {2147483647, 44489},
		{2147483648, math.MaxInt32 - 1}, {math.MaxInt64, math.MaxInt32},
	}
	for _, edge := range edges {
		emit(edge.seed, -1, edge.word)
	}
	emit(0, -2, 48271)
	for _, seed := range []uint64{17, 2718, 65537} {
		random := randv2.New(randv2.NewPCG(seed, 0))
		for range 20000 {
			emit(int64(random.Uint64()), random.IntN(607), int32(random.Uint32()))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
