package io_test

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"testing"
)

type goLeanMultiReaderFunc func([]byte) (int, error)

func (f goLeanMultiReaderFunc) Read(p []byte) (int, error) { return f(p) }

func TestGoLeanMultiReader(t *testing.T) {
	a, b := bytes.NewReader([]byte{1}), bytes.NewReader([]byte{2})
	for _, original := range [][]io.Reader{nil, {a}, {a, b}, {b, a, nil}} {
		input := slices.Clone(original)
		wrapped := io.MultiReader(input...)
		clear(input)
		if got := io.GoLeanMultiReaderList(wrapped); !slices.Equal(got, original) {
			t.Fatalf("constructor changed or aliased reader list: got %v, want %v", got, original)
		}
	}
	for _, buffer := range [][]byte{nil, {}, {0}, {1, 2, 255}} {
		want := bytes.Clone(buffer)
		if n, err := io.GoLeanEOFRead(buffer); n != 0 || err != io.EOF || !bytes.Equal(buffer, want) {
			t.Fatalf("eofReader.Read = (%d, %v, %x), want EOF and unchanged bytes", n, err, buffer)
		}
	}
	failures := []error{nil, io.EOF, errors.New("fixture")}
	codes := []struct{ n, tag int }{{0, 0}, {1, 0}, {0, 1}, {1, 1}, {0, 2}, {1, 2}}
	for size, combinations := 0, 1; size <= 3; size, combinations = size+1, 6*combinations {
		for code := range combinations {
			for _, nested := range []bool{false, true} {
				readers := make([]io.Reader, size)
				wantN, wantTag, wantRemaining := 0, 1, 0
				wantCalls, calls := 0, 0
				active := true
				for i, digits := 0, code; i < size; i, digits = i+1, digits/6 {
					step := codes[digits%6]
					readers[i] = goLeanMultiReaderFunc(func(p []byte) (int, error) {
						calls++
						if step.n != 0 {
							p[0] = 0x5a
						}
						return step.n, failures[step.tag]
					})
					if !active {
						continue
					}
					wantCalls++
					if step.tag == 1 && step.n == 0 {
						continue
					}
					active = false
					wantN, wantTag, wantRemaining = step.n, step.tag, size-i
					if wantTag == 1 {
						wantRemaining--
						if wantRemaining > 0 {
							wantTag = 0
						}
					}
				}
				reader := io.MultiReader(readers...)
				if nested {
					reader = io.MultiReader(reader)
				}
				buffer := []byte{0xa5, 0xa5}
				n, err, remaining := io.GoLeanMultiRead(reader, buffer[:1])
				wantByte := byte(0xa5)
				if wantN != 0 {
					wantByte = 0x5a
				}
				if n != wantN || err != failures[wantTag] || calls != wantCalls || remaining != wantRemaining ||
					buffer[0] != wantByte || buffer[1] != 0xa5 {
					t.Fatalf("size=%d code=%d nested=%t: got (%d %v slots=%d calls=%d bytes=%x), want (%d %v slots=%d calls=%d)",
						size, code, nested, n, err, remaining, calls, buffer, wantN, failures[wantTag], wantRemaining, wantCalls)
				}
			}
		}
	}
}
