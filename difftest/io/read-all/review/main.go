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

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

func main() {
	for _, terminal := range []error{io.EOF, errors.New("review reader failure")} {
		calls := 0
		reader := readerFunc(func(p []byte) (int, error) {
			calls++
			switch calls {
			case 1:
				return copy(p, []byte{0, 0xff}), nil
			case 2:
				return 0, nil
			case 3:
				return copy(p, []byte{0x55}), terminal
			default:
				log.Fatal("read after terminal error")
				return 0, nil
			}
		})
		result, err := io.ReadAll(reader)
		wantErr := terminal
		if terminal == io.EOF {
			wantErr = nil
		}
		if err != wantErr || calls != 3 || !bytes.Equal(result, []byte{0, 0xff, 0x55}) {
			log.Fatalf("read produced %x, %v after %d calls", result, err, calls)
		}
	}
	const rows = "0 2 0 0 255 0 0 1 1 85 1 0 11\n0 2 0 0 255 0 0 1 2 85 1 0 11\n"
	want := []string{"0 0 255 85", "2 0 255 85"}
	for i, got := range check.LeanRows("godiff-io-read-all", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("ReadAll control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed successful prefix and terminal byte controls")
}
