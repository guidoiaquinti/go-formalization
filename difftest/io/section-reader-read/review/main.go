package main

import (
	"fmt"
	"io"
	"log"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type readerAtFunc func([]byte, int64) (int, error)

func (f readerAtFunc) ReadAt(p []byte, at int64) (int, error) { return f(p, at) }

func wrappedSpanPanics(section *io.SectionReader) (panicked bool) {
	defer func() {
		if raised := recover(); raised != nil {
			failure, ok := raised.(runtime.Error)
			if !ok || !strings.Contains(failure.Error(), "slice bounds out of range") {
				panic(raised)
			}
			panicked = true
		}
	}()
	_, _ = section.Read(make([]byte, 3))
	return false
}

func main() {
	read := readerAtFunc(func([]byte, int64) (int, error) {
		log.Fatal("wrapped span unexpectedly delegated")
		return 0, nil
	})
	section := io.NewSectionReader(read, -2, -1)
	if !wrappedSpanPanics(section) {
		log.Fatal("expected a bounds panic for the wrapped span")
	}
	if position, err := section.Seek(0, io.SeekCurrent); position != 0 || err != nil {
		log.Fatalf("cursor after panic = (%d, %v)", position, err)
	}
	out := check.LeanRows("godiff-io-section-reader-read", 1, strings.NewReader("-2 -1 3 2 0\n"))
	if out[0] != "bounds panic" {
		log.Fatalf("wrapped span: got %q, want bounds panic", out[0])
	}
	fmt.Println("Go and Lean passed the wrapped-span control")
}
