package io_test

import (
	"io"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanReviewConstructor(t *testing.T) {
	a, b, poison := strings.NewReader("a"), strings.NewReader("b"), strings.NewReader("unused")
	nested := io.MultiReader(a, b)
	input := []io.Reader{b, nested, nil, b}
	first, second := io.MultiReader(input...), io.MultiReader(input...)
	if first == second {
		t.Fatal("constructor reused a wrapper")
	}
	input[0], input[1], input[2], input[3] = poison, poison, poison, poison
	want := []io.Reader{b, nested, nil, b}
	for _, wrapped := range []io.Reader{first, second} {
		if got := io.GoLeanMultiReaderList(wrapped); !slices.Equal(got, want) {
			t.Fatalf("stored readers changed, reordered or flattened: %v", got)
		}
	}
	t.Log("2 constructions passed; aliasing, reversing or flattening the input disagrees on both")
}
