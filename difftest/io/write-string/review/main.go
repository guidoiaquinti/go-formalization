package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type writeFunc func([]byte) (int, error)

func (f writeFunc) Write(p []byte) (int, error) { return f(p) }

type both struct {
	writeFunc
	stringFn func(string) (int, error)
}

func (w both) WriteString(s string) (int, error) { return w.stringFn(s) }

func main() {
	const payload = "\x00\xffé"
	sentinel := errors.New("review callback error")
	for _, direct := range []bool{false, true} {
		calls := 0
		checkPayload := func(s string) (int, error) {
			calls++
			if s != payload {
				log.Fatalf("altered bytes: %x", s)
			}
			return 1, sentinel
		}
		var w io.Writer = writeFunc(func(p []byte) (int, error) {
			if direct {
				log.Fatal("Writer called instead of StringWriter")
			}
			return checkPayload(string(p))
		})
		if direct {
			w = both{w.(writeFunc), checkPayload}
		}
		if n, err := io.WriteString(w, payload); n != 1 || err != sentinel || calls != 1 {
			log.Fatalf("callback result or count changed: count=%d err=%v calls=%d", n, err, calls)
		}
	}
	rows := "0 1 1 0 255 195 169\n1 1 1 0 255 195 169\n"
	want := []string{"bytes 1 1", "string 1 1"}
	for i, got := range check.LeanRows("godiff-io-write-string", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("WriteString control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Two WriteString controls passed")
}
