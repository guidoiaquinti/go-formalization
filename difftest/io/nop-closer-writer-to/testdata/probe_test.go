package io_test

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

type goLeanTransfer func(io.Writer) (int64, error)

func (goLeanTransfer) Read([]byte) (int, error)             { panic("WriteTo unexpectedly called Read") }
func (f goLeanTransfer) WriteTo(w io.Writer) (int64, error) { return f(w) }

func TestGoLeanNopCloserWriteTo(t *testing.T) {
	func() {
		defer func() {
			if _, ok := recover().(*runtime.TypeAssertionError); !ok {
				t.Fatal("zero wrapper did not panic on the WriterTo assertion")
			}
		}()
		io.GoLeanNopCloserWriteTo(nil, nil)
	}()
	file, err := os.Open(os.Getenv("GOLEAN_NOP_CLOSER_WRITE_TO_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := bufio.NewReader(file)
	errFixture := errors.New("fixture transfer failure")
	var nilBuffer *bytes.Buffer
	var buffer bytes.Buffer
	writers := []io.Writer{nil, nilBuffer, &buffer}
	profiles := 0
	for {
		var writerTag, errorTag int
		var count int64
		_, err := fmt.Fscan(input, &writerTag, &count, &errorTag)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		profiles++
		writer := writers[writerTag]
		var failure error
		if errorTag != 0 {
			failure = errFixture
		}
		calls := 0
		reader := goLeanTransfer(func(got io.Writer) (int64, error) {
			calls++
			if got != writer {
				t.Fatalf("profile %d: changed destination identity", profiles)
			}
			return count, failure
		})
		got, gotError := io.GoLeanNopCloserWriteTo(reader, writer)
		if calls != 1 || got != count || gotError != failure {
			t.Fatalf("profile %d: WriteTo=(%d, %v) in %d calls, want (%d, %v) in one", profiles, got, gotError, calls, count, failure)
		}
	}
	if profiles != 50418 {
		t.Fatalf("read %d profiles, want 50418", profiles)
	}
}
