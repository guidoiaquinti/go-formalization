package io_test

import (
	"io"
	"testing"
)

type reviewingEndpoint struct {
	reads, writes int
}

func (e *reviewingEndpoint) Read([]byte) (int, error) {
	e.reads++
	return 0, io.EOF
}

func (e *reviewingEndpoint) Write(p []byte) (int, error) {
	e.writes++
	return len(p), nil
}

func TestGoLeanReviewConstructor(t *testing.T) {
	a, b := new(reviewingEndpoint), new(reviewingEndpoint)
	for _, endpoints := range [][2]*reviewingEndpoint{{a, b}, {b, a}, {a, a}} {
		first := io.TeeReader(endpoints[0], endpoints[1])
		second := io.TeeReader(endpoints[0], endpoints[1])
		if first == second {
			t.Fatal("constructor reused a tee wrapper")
		}
		for _, wrapped := range []io.Reader{first, second} {
			reader, writer, ok := io.GoLeanTeeReaderEndpoints(wrapped)
			if !ok || reader != endpoints[0] || writer != endpoints[1] {
				t.Fatalf("constructor changed its endpoints: %v, %v", reader, writer)
			}
		}
	}
	if *a != (reviewingEndpoint{}) || *b != (reviewingEndpoint{}) {
		t.Fatalf("constructor invoked an endpoint: %+v, %+v", a, b)
	}
	t.Log("6 constructions passed; swapping endpoints disagrees on the 4 distinct-endpoint constructions")
}
