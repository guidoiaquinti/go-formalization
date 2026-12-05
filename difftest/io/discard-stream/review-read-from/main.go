package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

func main() {
	other := errors.New("review terminal failure")
	for _, terminal := range []error{io.EOF, other} {
		calls := 0
		reader := readerFunc(func(p []byte) (int, error) {
			if len(p) != 8192 {
				log.Fatalf("discard requested %d bytes", len(p))
			}
			calls++
			switch calls {
			case 1:
				return copy(p, []byte{1, 2}), nil
			case 2:
				return 0, nil
			case 3:
				return copy(p, []byte{3, 4, 5}), terminal
			default:
				log.Fatal("discard read after terminal error")
				return 0, nil
			}
		})
		n, err := io.Discard.(io.ReaderFrom).ReadFrom(reader)
		wantErr := terminal
		if terminal == io.EOF {
			wantErr = nil
		}
		if n != 5 || err != wantErr || calls != 3 {
			log.Fatalf("discard result (%d, %v) after %d calls", n, err, calls)
		}
	}
	rows := "1 2 0 0 0 3 1 4 0\n1 2 0 0 0 3 2 4 0\n"
	want := []string{"5 0", "5 2"}
	for i, got := range check.LeanRows("godiff-io-discard-stream", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("discard read control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed discard prefix and terminal-count controls")
}
