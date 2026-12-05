package io_test

import (
	"errors"
	"io"
	"testing"
)

type transferReviewReader func([]byte) (int, error)

func (f transferReviewReader) Read(p []byte) (int, error) { return f(p) }

type transferReviewWriter func([]byte) (int, error)

func (f transferReviewWriter) Write(p []byte) (int, error) { return f(p) }

func TestGoLeanMultiReaderTransferReview(t *testing.T) {
	for _, test := range []struct {
		name    string
		scratch []byte
		size    int
	}{
		{"default", nil, 32768},
		{"supplied", make([]byte, 19), 19},
	} {
		t.Run(test.name, func(t *testing.T) {
			failure := errors.New("review writer failure")
			var scratchAddress *byte
			if test.scratch != nil {
				scratchAddress = &test.scratch[0]
			}
			var events, output []byte
			reader := func(chunks ...string) io.Reader {
				return transferReviewReader(func(p []byte) (int, error) {
					if len(p) != test.size {
						t.Fatalf("scratch size = %d, want %d", len(p), test.size)
					}
					if scratchAddress == nil {
						scratchAddress = &p[0]
					}
					if &p[0] != scratchAddress {
						t.Fatal("transfer changed scratch addresses within one call")
					}
					if len(chunks) == 0 {
						t.Fatal("transfer revisited an exhausted reader")
					}
					events = append(events, chunks[0][0])
					n := copy(p, chunks[0])
					chunks = chunks[1:]
					return n, io.EOF
				})
			}
			nested := io.MultiReader(reader("BC"), reader("DE", "R"))
			outer := io.MultiReader(reader("A"), nested, reader("F"))
			nestedSlots, outerSlots := io.GoLeanMultiReaderSlots(nested), io.GoLeanMultiReaderSlots(outer)
			dst := transferReviewWriter(func(p []byte) (int, error) {
				if string(p) == "DE" {
					output = append(output, p[0])
					return 1, failure
				}
				output = append(output, p...)
				return len(p), nil
			})
			n, err, remaining := io.GoLeanMultiReaderTransfer(outer, dst, test.scratch)
			if n != 4 || err != failure || remaining != 2 || string(events) != "ABD" || string(output) != "ABCD" {
				t.Fatalf("failed transfer = (%d, %v, %d), reads %q, output %q", n, err, remaining, events, output)
			}
			if outerSlots[0] != nil || nestedSlots[0] != nil || &io.GoLeanMultiReaderSlots(outer)[0] != &outerSlots[1] ||
				&io.GoLeanMultiReaderSlots(nested)[0] != &nestedSlots[1] {
				t.Fatal("transfer did not clear completed slots and retain the failing reader at each depth")
			}

			// The failed reader produces a new marker at its current position.
			if test.scratch == nil {
				scratchAddress = nil
			}
			n, err, remaining = io.GoLeanMultiReaderTransfer(outer, dst, test.scratch)
			if n != 2 || err != nil || remaining != 0 || string(events) != "ABDRF" || string(output) != "ABCDRF" {
				t.Fatalf("resumed transfer = (%d, %v, %d), reads %q, output %q", n, err, remaining, events, output)
			}
			if io.GoLeanMultiReaderSlots(outer) != nil || io.GoLeanMultiReaderSlots(nested) != nil {
				t.Fatal("transfer did not clear both lists after success")
			}
		})
	}
}
