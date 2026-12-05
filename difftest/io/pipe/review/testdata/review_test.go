package io_test

import (
	"io"
	"testing"
)

func TestGoLeanReviewPipeState(t *testing.T) {
	if failure := io.GoLeanReviewPipeState(); failure != "" {
		t.Fatal(failure)
	}
}
