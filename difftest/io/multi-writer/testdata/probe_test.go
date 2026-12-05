package io_test

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"testing"
)

type goLeanMultiByteWriter func([]byte) (int, error)

func (f goLeanMultiByteWriter) Write(p []byte) (int, error) { return f(p) }

type goLeanMultiStringWriter struct {
	goLeanMultiByteWriter
	direct func(string) (int, error)
}

func (w goLeanMultiStringWriter) WriteString(s string) (int, error) { return w.direct(s) }

func TestGoLeanMultiWriter(t *testing.T) {
	a, b := new(bytes.Buffer), new(bytes.Buffer)
	for _, original := range [][]io.Writer{nil, {a}, {a, b}, {b, a, nil}} {
		input := slices.Clone(original)
		half := len(input) / 2
		w := io.MultiWriter(io.MultiWriter(input[:half]...), io.MultiWriter(input[half:]...))
		clear(input)
		if got := io.GoLeanMultiWriterList(w); !slices.Equal(got, original) {
			t.Fatalf("constructor changed or aliased writers: got %v, want %v", got, original)
		}
	}
	failure := errors.New("fixture write")
	payload := []byte{0, 0x80, 0xff}
	for size, combinations := 0, 1; size <= 3; size, combinations = size+1, 8*combinations {
		for code := range combinations {
			for _, asString := range []bool{false, true} {
				wantN, wantCalls := len(payload), size
				var wantError error
				var trace []int
				writers := make([]io.Writer, size)
				for i, digits := 0, code; i < size; i, digits = i+1, digits/8 {
					count, flag := len(payload), digits%8
					var delegateError error
					if flag&1 != 0 {
						count--
					}
					if flag&2 != 0 {
						delegateError = failure
					}
					if wantError == nil && (count != len(payload) || delegateError != nil) {
						wantN, wantError, wantCalls = count, delegateError, i+1
						if wantError == nil {
							wantError = io.ErrShortWrite
						}
					}
					run := func(p []byte, calledString bool) (int, error) {
						trace = append(trace, i)
						if !bytes.Equal(p, payload) || calledString != (asString && flag&4 != 0) {
							t.Fatalf("size=%d code=%d writer=%d: wrong dispatch or payload", size, code, i)
						}
						return count, delegateError
					}
					fallback := goLeanMultiByteWriter(func(p []byte) (int, error) { return run(p, false) })
					writers[i] = fallback
					if flag&4 != 0 {
						writers[i] = goLeanMultiStringWriter{fallback, func(s string) (int, error) { return run([]byte(s), true) }}
					}
				}
				n, err := io.GoLeanMultiWrite(io.MultiWriter(writers...), payload, asString)
				if n != wantN || err != wantError || len(trace) != wantCalls {
					t.Fatalf("size=%d code=%d string=%t: got (%d %v calls=%v), want (%d %v calls=%d)", size, code, asString, n, err, trace, wantN, wantError, wantCalls)
				}
				for i, j := range trace {
					if i != j {
						t.Fatalf("wrong writer order %v", trace)
					}
				}
			}
		}
	}
}
