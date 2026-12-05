package types

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesConcat(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CONCAT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	add := func(backing []int, offset, length, spare, value int) {
		t.Helper()
		input := backing[offset : offset+length : offset+length+spare]
		original := slices.Clone(backing)
		want := make([]int, length+1)
		copy(want, input)
		want[length] = value

		got := concat(input, value)
		if !slices.Equal(got, want) || !slices.Equal(backing, original) {
			t.Fatalf("concat(%v len=%d cap=%d, %d) = %v, want %v and unchanged original storage",
				input, length, cap(input), value, got, want)
		}

		addresses := make(map[*int]bool, len(backing))
		for i := range backing {
			addresses[&backing[i]] = true
		}
		resultBacking := got[:cap(got)]
		for i := range resultBacking {
			if addresses[&resultBacking[i]] {
				t.Fatalf("output aliases the original allocation at result index %d", i)
			}
		}

		fmt.Fprintf(rows, "%d %d", offset+spare, value)
		for _, x := range input {
			fmt.Fprintf(rows, " %d", x)
		}
		result := make([]string, len(got))
		for i, x := range got {
			result[i] = strconv.Itoa(x)
		}
		fmt.Fprintf(rows, "|separate:%s\n", strings.Join(result, ","))

		for i := range resultBacking {
			resultBacking[i] = ^resultBacking[i]
		}
		if !slices.Equal(backing, original) {
			t.Fatal("writing through the result changed the input backing array")
		}
		resultSnapshot := slices.Clone(resultBacking)
		for i := range backing {
			backing[i] = ^backing[i]
		}
		if !slices.Equal(resultBacking, resultSnapshot) {
			t.Fatal("writing through the input backing array changed the result")
		}
	}
	values := []int{math.MinInt, -1, 0, 1, math.MaxInt}
	for _, value := range values {
		add(nil, 0, 0, 0, value)
		for _, length := range []int{0, 1, 2, 7, 8, 15, 16, 31, 32} {
			for _, spare := range []int{0, 1, 8} {
				for _, offset := range []int{0, 2} {
					backing := make([]int, offset+length+spare+1)
					for i := range backing {
						backing[i] = values[i%len(values)]
					}
					add(backing, offset, length, spare, value)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			offset, length, spare := random.IntN(5), random.IntN(49), random.IntN(9)
			backing := make([]int, offset+length+spare+1)
			for i := range backing {
				backing[i] = int(random.Uint64())
			}
			add(backing, offset, length, spare, int(random.Uint64()))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
