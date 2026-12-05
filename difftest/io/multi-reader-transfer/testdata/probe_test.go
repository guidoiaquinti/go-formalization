package io_test

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type goLeanTransferReader func([]byte) (int, error)

func (f goLeanTransferReader) Read(p []byte) (int, error) { return f(p) }

type goLeanTransferWriter func([]byte) (int, error)

func (f goLeanTransferWriter) Write(p []byte) (int, error) { return f(p) }

func TestGoLeanMultiReaderTransfer(t *testing.T) {
	failure := errors.New("fixture read")
	for size, combinations := 0, 1; size <= 3; size, combinations = size+1, 4*combinations {
		for code := range combinations {
			for _, supplied := range []bool{false, true} {
				readers := make([]io.Reader, size)
				var scratch []byte
				wantLength := 32768
				if supplied {
					scratch = make([]byte, 17)
					wantLength = len(scratch)
				}
				var address *byte
				var output, want []byte
				var wantError error
				wantRemaining := 0
				for i, digits := 0, code; i < size; i, digits = i+1, digits/4 {
					count, flag := digits%2, digits%4
					value := byte(i + 1)
					if wantError == nil {
						if count > 0 {
							want = append(want, value)
						}
						if flag >= 2 {
							wantError, wantRemaining = failure, size-i
						}
					}
					reader := goLeanTransferReader(func(p []byte) (int, error) {
						if len(p) != wantLength {
							t.Fatalf("got buffer size %d, want %d", len(p), wantLength)
						}
						if address == nil {
							address = &p[0]
						}
						if address != &p[0] || (supplied && &p[0] != &scratch[0]) {
							t.Fatal("buffer was not reused across nested inputs")
						}
						if count > 0 {
							p[0] = value
						}
						if flag >= 2 {
							return count, failure
						}
						return count, io.EOF
					})
					readers[i] = io.MultiReader(reader)
				}
				dst := goLeanTransferWriter(func(p []byte) (int, error) {
					output = append(output, p...)
					return len(p), nil
				})
				outer := io.MultiReader(readers...)
				n, err, remaining := io.GoLeanMultiReaderTransfer(outer, dst, scratch)
				if n != int64(len(want)) || err != wantError || remaining != wantRemaining || !bytes.Equal(output, want) {
					t.Fatalf("size=%d code=%d supplied=%t: got (%d %v slots=%d bytes=%x), want (%d %v slots=%d bytes=%x)",
						size, code, supplied, n, err, remaining, output, len(want), wantError, wantRemaining, want)
				}
				if wantError != nil {
					output = nil
					address = nil
					retried, retryErr, slots := io.GoLeanMultiReaderTransfer(outer, dst, scratch)
					failedCount := (code >> (2 * (size - wantRemaining))) & 1
					if retried != int64(failedCount) || retryErr != failure || slots != wantRemaining || len(output) != failedCount {
						t.Fatalf("retry from failed reader got (%d %v slots=%d bytes=%x)", retried, retryErr, slots, output)
					}
				}
			}
		}
	}
}
