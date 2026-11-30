package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	N, Shift int
	X, Want  string
}

// Encode literal low-word-first vectors for the shared decimal protocol.
func vector(words ...uint64) string {
	var hex strings.Builder
	for i := len(words) - 1; i >= 0; i-- {
		fmt.Fprintf(&hex, "%0*x", strconv.IntSize/4, words[i])
	}
	result, ok := new(big.Int).SetString(hex.String(), 16)
	if !ok {
		log.Fatal("invalid fixed vector")
	}
	return result.String()
}

func result(carry uint64, words ...uint64) string {
	return fmt.Sprintf("%s:%d", vector(words...), carry)
}

// Shift each set bit into a visible or returned position independently.
func bitSweep() []fixture {
	const width = strconv.IntSize
	rng := rand.New(rand.NewSource(379))
	rows := make([]fixture, 512)
	for i := range rows {
		n, shift := i%17, i%width
		input := make([]uint64, n)
		left, right := make([]uint64, n), make([]uint64, n)
		var high, low uint64
		for j := range input {
			input[j] = rng.Uint64() & uint64(^uint(0))
			for bit := range width {
				if input[j]>>bit&1 == 0 {
					continue
				}
				position := j*width + bit
				l, r := position+shift, position-shift
				if l >= n*width {
					high |= 1 << (l - n*width)
				} else {
					left[l/width] |= 1 << (l % width)
				}
				if r < 0 {
					low |= 1 << (width + r)
				} else {
					right[r/width] |= 1 << (r % width)
				}
			}
		}
		// Encode an empty word vector as a single zero.
		if n == 0 {
			input, left, right = []uint64{0}, []uint64{0}, []uint64{0}
		}
		rows[i] = fixture{n, shift, vector(input...), result(high, left...) + "|" + result(low, right...)}
	}
	return rows
}

func main() {
	const width = strconv.IntSize
	high := uint64(1) << (width - 1)
	max := uint64(^uint(0))
	two := func(left, right string) string { return left + "|" + right }
	cases := []fixture{
		{0, width - 1, "0", "0:0|0:0"},
		{2, 0, vector(7, high), two(result(0, 7, high), result(0, 7, high))},
		{2, 1, vector(1, high), two(result(1, 2, 0), result(high, 0, high/2))},
		{2, 1, vector(0, 1), two(result(0, 0, 2), result(0, high, 0))},
		{2, width - 1, vector(max, max), two(result(high-1, high, max), result(max-1, max, 1))},
	}
	cases = append(cases, bitSweep()...)
	f, err := os.CreateTemp("", "review-word-shift-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, width, c.N, c.X, c.Shift)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_VECTOR_SHIFT", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanVectorShift", "difftest/math/big/vector-shift/testdata/shift_test.go"))
	rows := check.LeanRows("godiff-math-big-vector-shift", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d gave %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, side int
		wrong     string
	}{
		{1, 0, result(0, 0, 0)}, {1, 1, result(0, 0, 0)},
		{2, 0, result(high, 2, 0)}, {2, 1, result(1, 0, high/2)},
		{3, 1, result(0, 0, 0)}, {4, 0, result(high-1, 0, 0)},
	} {
		if strings.Split(rows[m.row], "|")[m.side] == m.wrong {
			log.Fatalf("row %d side %d accepted %q", m.row, m.side, m.wrong)
		}
	}
	log.Print("five literal and 512 bit-routing shift rows passed with Go and Lean, rejecting six wrong observations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
