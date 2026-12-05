package io_test

import (
	"bytes"
	"io"
	"slices"
	"testing"
)

func TestGoLeanReviewConstructor(t *testing.T) {
	a, b, c := new(bytes.Buffer), new(bytes.Buffer), new(bytes.Buffer)
	innerInput := []io.Writer{a, nil, b}
	inner := io.MultiWriter(innerInput...)
	clear(innerInput)
	input := []io.Writer{b, io.MultiWriter(), inner, c}
	first, second := io.MultiWriter(input...), io.MultiWriter(input...)
	if first == second {
		t.Fatal("constructor reused a wrapper")
	}
	clear(input)
	want := []io.Writer{b, a, nil, b, c}
	for _, wrapped := range []io.Writer{first, second} {
		if got := io.GoLeanMultiWriterList(wrapped); !slices.Equal(got, want) {
			t.Fatalf("stored writers changed, reordered or not flattened: %v", got)
		}
	}
	t.Log("2 constructions passed; reversing groups or retaining a nested wrapper disagrees on both")
}
