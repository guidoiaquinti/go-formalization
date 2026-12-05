package io_test

import (
	"io"
	"testing"
)

type goLeanTeeSource struct{ reads int }

func (s *goLeanTeeSource) Read([]byte) (int, error) {
	s.reads++
	return 0, io.EOF
}

type goLeanTeeDestination struct{ writes int }

func (d *goLeanTeeDestination) Write(p []byte) (int, error) {
	d.writes++
	return len(p), nil
}

func TestGoLeanTeeReader(t *testing.T) {
	var nilSource *goLeanTeeSource
	var nilDestination *goLeanTeeDestination
	var sourceA, sourceB goLeanTeeSource
	var destinationA, destinationB goLeanTeeDestination
	readers := []io.Reader{nil, nilSource, &sourceA, &sourceB}
	writers := []io.Writer{nil, nilDestination, &destinationA, &destinationB}
	for i, reader := range readers {
		for j, writer := range writers {
			first, second := io.TeeReader(reader, writer), io.TeeReader(reader, writer)
			if first == second {
				t.Fatalf("reader=%d writer=%d: constructor returned the same wrapper twice", i, j)
			}
			for _, wrapped := range []io.Reader{first, second} {
				gotReader, gotWriter, ok := io.GoLeanTeeReaderEndpoints(wrapped)
				if !ok || gotReader != reader || gotWriter != writer {
					t.Fatalf("reader=%d writer=%d: wrapper did not retain both endpoint identities", i, j)
				}
			}
		}
	}
	if sourceA.reads != 0 || sourceB.reads != 0 || destinationA.writes != 0 || destinationB.writes != 0 {
		t.Fatal("TeeReader construction caused I/O")
	}
}
