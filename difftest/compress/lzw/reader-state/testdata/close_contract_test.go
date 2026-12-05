package lzw_test

import (
	"bytes"
	"compress/lzw"
	"testing"
)

func TestCloseWithBufferedLZWOutput(t *testing.T) {
	var compressed bytes.Buffer
	w := lzw.NewWriter(&compressed, lzw.LSB, 8)
	if n, err := w.Write([]byte("AB")); n != 2 || err != nil {
		t.Fatalf("write = %d, %v", n, err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r := lzw.NewReader(&compressed, lzw.LSB, 8)
	var p [1]byte
	if n, err := r.Read(p[:]); n != 1 || err != nil || p[0] != 'A' {
		t.Fatalf("first read = %d, %v, %q", n, err, p[0])
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	// The documented expectation is an error on the first read after Close.
	// Keep the pinned conflicting observation so a future fix triggers review.
	if n, err := r.Read(p[:]); n != 1 || err != nil || p[0] != 'B' {
		t.Fatalf("pinned disagreement changed: first post-Close read = %d, %v, %q", n, err, p[0])
	}
	if n, err := r.Read(p[:]); n != 0 || err == nil || err.Error() != "lzw: reader/writer is closed" {
		t.Fatalf("second post-Close read = %d, %v", n, err)
	}
}
