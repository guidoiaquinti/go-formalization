package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type readerAtFunc func([]byte, int64) (int, error)

func (f readerAtFunc) ReadAt(p []byte, at int64) (int, error) { return f(p, at) }

func main() {
	failure := errors.New("review ReaderAt failure")
	for _, delegated := range []error{nil, failure} {
		calls := 0
		section := io.NewSectionReader(readerAtFunc(func(p []byte, at int64) (int, error) {
			calls++
			if len(p) != 1 || at != 10 {
				log.Fatalf("delegated unexpected request (%d, %d)", at, len(p))
			}
			p[0] = 77
			return 1, delegated
		}), 8, 3)
		if _, err := section.Seek(1, io.SeekStart); err != nil {
			log.Fatal(err)
		}
		buffer := []byte{99, 99, 99}
		n, err := section.ReadAt(buffer, 2)
		wantErr := delegated
		if wantErr == nil {
			wantErr = io.EOF
		}
		if n != 1 || err != wantErr || calls != 1 || !bytes.Equal(buffer, []byte{77, 99, 99}) {
			log.Fatalf("ReadAt = (%d, %v), calls %d and bytes %v", n, err, calls, buffer)
		}
		if position, err := section.Seek(0, io.SeekCurrent); position != 1 || err != nil {
			log.Fatalf("cursor after ReadAt = (%d, %v)", position, err)
		}
	}
	rows := "8 3 0 1 2 3 0\n8 3 0 1 2 3 2\n"
	want := []string{"ok 0 | 10 1 1 1", "ok 0 | 10 1 1 2"}
	for i, got := range check.LeanRows("godiff-io-section-reader-position", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("ReadAt control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed truncated ReadAt controls")
}
