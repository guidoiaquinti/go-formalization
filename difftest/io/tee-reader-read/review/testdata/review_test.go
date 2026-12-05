package io_test

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type prefixReader func([]byte) (int, error)

func (f prefixReader) Read(p []byte) (int, error) { return f(p) }

type prefixWriter func([]byte) (int, error)

func (f prefixWriter) Write(p []byte) (int, error) { return f(p) }

func TestGoLeanReviewTeePrefix(t *testing.T) {
	writeFailure := errors.New("review write failure")
	payload := []byte{0xff, 0, 0x7f}
	buffer := []byte{99, 99, 99, 99, 99}
	sequence := 0
	r := prefixReader(func(p []byte) (int, error) {
		sequence++
		return copy(p, payload), io.EOF
	})
	w := prefixWriter(func(p []byte) (int, error) {
		if sequence != 1 || !bytes.Equal(p, payload) {
			t.Fatalf("got prefix %v at callback step %d", p, sequence)
		}
		sequence++
		return len(p), writeFailure
	})
	n, err := io.GoLeanTeeRead(r, w, buffer)
	if n != 3 || err != writeFailure || sequence != 2 || !bytes.Equal(buffer, []byte{0xff, 0, 0x7f, 99, 99}) {
		t.Fatalf("got (%d, %v), callbacks %d and buffer %v", n, err, sequence, buffer)
	}
}
