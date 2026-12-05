package io_test

import (
	"io"
	"math"
	"math/rand/v2"
	"testing"
)

type goLeanOffsetEndpoint struct{ calls int }

func (w *goLeanOffsetEndpoint) WriteAt(p []byte, _ int64) (int, error) {
	w.calls++
	return len(p), nil
}

func TestGoLeanNewOffsetWriter(t *testing.T) {
	var endpoint goLeanOffsetEndpoint
	var typedNil *goLeanOffsetEndpoint
	writers := []io.WriterAt{nil, typedNil, &endpoint}
	record := func(tag int, offset int64) {
		got := io.NewOffsetWriter(writers[tag], offset)
		second := io.NewOffsetWriter(writers[tag], offset)
		if got == nil || second == nil || got == second || endpoint.calls != 0 {
			t.Fatalf("tag=%d offset=%d: missing fresh wrappers or constructor performed I/O", tag, offset)
		}
		for _, wrapped := range []*io.OffsetWriter{got, second} {
			writer, base, current := io.GoLeanOffsetWriterState(wrapped)
			if writer != writers[tag] || base != offset || current != offset {
				t.Fatalf("tag=%d offset=%d: constructor did not retain the writer and offsets", tag, offset)
			}
		}
	}
	for tag := range writers {
		for _, offset := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
			record(tag, offset)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			record(random.IntN(3), int64(random.Uint64()))
		}
	}
}
