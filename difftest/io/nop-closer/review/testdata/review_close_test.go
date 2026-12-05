package io_test

import (
	"errors"
	"io"
	"testing"
)

type retainedCloser struct {
	reads int
	t     *testing.T
}

func (r *retainedCloser) Read(p []byte) (int, error) {
	r.reads++
	p[0] = byte(r.reads)
	return 1, nil
}

func (r *retainedCloser) Close() error {
	r.t.Fatal("nopCloser forwarded Close")
	return errors.New("reader was closed")
}

func TestGoLeanReviewPlainNopClose(t *testing.T) {
	r := &retainedCloser{t: t}
	wrapper := io.NopCloser(r)
	for i := 1; i <= 3; i++ {
		if err, exact := io.GoLeanPlainNopClose(wrapper); err != nil || !exact || r.reads != i-1 {
			t.Fatalf("Close = (%v, %t), reads = %d", err, exact, r.reads)
		}
		var next [1]byte
		if n, err := wrapper.Read(next[:]); n != 1 || err != nil || next[0] != byte(i) {
			t.Fatalf("subsequent read = (%d, %v), data %v", n, err, next)
		}
	}
}
