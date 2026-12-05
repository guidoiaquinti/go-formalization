package main

import (
	"bytes"
	"errors"
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type byteWriter func([]byte) (int, error)

func (w byteWriter) Write(p []byte) (int, error) { return w(p) }

type stringWriter struct {
	byteWriter
	direct func(string) (int, error)
}

func (w stringWriter) WriteString(s string) (int, error) { return w.direct(s) }

func main() {
	payload := []byte{0, 0x80, 0xff}
	failure := errors.New("review write failure")
	calls := 0
	full := byteWriter(func(p []byte) (int, error) {
		calls++
		if !bytes.Equal(p, payload) {
			log.Fatalf("first writer got %x, want %x", p, payload)
		}
		return len(p), nil
	})
	stop := byteWriter(func(p []byte) (int, error) {
		calls++
		if !bytes.Equal(p, payload) {
			log.Fatalf("second writer got %x, want %x", p, payload)
		}
		return 2, failure
	})
	never := byteWriter(func([]byte) (int, error) {
		log.Fatal("unexpected fallback or write after failure")
		return 0, failure
	})
	if n, err := io.MultiWriter(full, stop, never).Write(payload); n != 2 || err != failure || calls != 2 {
		log.Fatalf("Write = (%d, %v), calls %d", n, err, calls)
	}

	calls = 0
	direct := stringWriter{never, func(s string) (int, error) {
		calls++
		if s != string(payload) {
			log.Fatalf("string writer got %x, want %x", s, payload)
		}
		return len(s), nil
	}}
	if n, err := io.MultiWriter(full, direct).(io.StringWriter).WriteString(string(payload)); n != 3 || err != nil || calls != 2 {
		log.Fatalf("WriteString = (%d, %v), calls %d", n, err, calls)
	}
	const rows = "1 3 3 0 0 2 1 0\n1 3 3 0 0 3 0 1\n"
	want := []string{"2 1 | 2 1", "3 0 | 3 0"}
	for i, got := range check.LeanRows("godiff-io-multi-writer", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("review case %d got %q, want %q", i, got, want[i])
		}
	}
}
