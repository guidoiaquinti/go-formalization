package io_test

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type reviewCopyReader func([]byte) (int, error)
type reviewCopyWriter func([]byte) (int, error)

func (f reviewCopyReader) Read(p []byte) (int, error)  { return f(p) }
func (f reviewCopyWriter) Write(p []byte) (int, error) { return f(p) }

func TestGoLeanReviewBufferedCopy(t *testing.T) {
	writerError := errors.New("review write failure")
	chunks := [][]byte{{0xff, 0}, {4, 5, 6}}
	scratch := make([]byte, 5)
	readCalls, writeCalls := 0, 0
	reader := reviewCopyReader(func(p []byte) (int, error) {
		if readCalls >= len(chunks) || readCalls != writeCalls || len(p) != len(scratch) || &p[0] != &scratch[0] {
			t.Fatalf("unexpected read or scratch at call %d", readCalls)
		}
		n := copy(p, chunks[readCalls])
		readCalls++
		if readCalls == len(chunks) {
			return n, io.EOF
		}
		return n, nil
	})
	writer := reviewCopyWriter(func(p []byte) (int, error) {
		if writeCalls >= len(chunks) || readCalls != writeCalls+1 || !bytes.Equal(p, chunks[writeCalls]) {
			t.Fatalf("unexpected write at call %d: %x", writeCalls, p)
		}
		writeCalls++
		if writeCalls == len(chunks) {
			return 1, writerError
		}
		return len(p), nil
	})
	n, err := io.GoLeanCopyBuffer(writer, reader, scratch)
	if n != 3 || err != writerError || readCalls != 2 || writeCalls != 2 {
		t.Fatalf("copy returned (%d, %v), reads=%d writes=%d", n, err, readCalls, writeCalls)
	}
}
