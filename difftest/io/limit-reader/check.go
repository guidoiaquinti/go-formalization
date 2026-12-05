package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type probeReader int

func (r *probeReader) Read([]byte) (int, error) {
	*r++
	return 0, io.EOF
}

type sliceReader []byte

func (sliceReader) Read([]byte) (int, error) { panic("construction called Read") }

func main() {
	var input strings.Builder
	var expected []string
	var ordinary probeReader
	var nilPointer *probeReader
	slice := sliceReader{1, 2}
	readers := []io.Reader{nil, nilPointer, &ordinary, slice}
	record := func(tag int, limit int64) {
		reader := readers[tag]
		got, ok := io.LimitReader(reader, limit).(*io.LimitedReader)
		other, otherOK := io.LimitReader(reader, limit).(*io.LimitedReader)
		if !ok || !otherOK || got == nil || other == nil || got == other || got.N != limit || other.N != limit {
			log.Fatalf("reader tag=%d limit=%d: LimitReader did not return fresh wrappers preserving the limit", tag, limit)
		}
		for _, wrapped := range []*io.LimitedReader{got, other} {
			if original, isSlice := reader.(sliceReader); isSlice {
				gotSlice, ok := wrapped.R.(sliceReader)
				if !ok || len(gotSlice) != len(original) || &gotSlice[0] != &original[0] {
					log.Fatalf("reader tag=%d limit=%d: slice reader was changed", tag, limit)
				}
			} else if wrapped.R != reader {
				log.Fatalf("reader tag=%d limit=%d: reader identity changed", tag, limit)
			}
		}
		if ordinary != 0 {
			log.Fatalf("reader tag=%d limit=%d: constructor called the reader", tag, limit)
		}
		want := fmt.Sprintf("%d %d", tag, limit)
		fmt.Fprintln(&input, want)
		expected = append(expected, want)
	}
	for tag := range readers {
		for _, limit := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
			record(tag, limit)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			record(random.IntN(len(readers)), int64(random.Uint64()))
		}
	}
	for i, got := range check.LeanRows("godiff-io-limit-reader", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d LimitReader cases matched in Go and Lean\n", len(expected))
}
