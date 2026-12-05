package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

type readerFrom struct{}

func (readerFrom) Write([]byte) (int, error) { log.Fatal("unexpected buffered write"); return 0, nil }
func (readerFrom) ReadFrom(src io.Reader) (int64, error) {
	if limited, ok := src.(*io.LimitedReader); !ok || limited.N != 2 {
		log.Fatal("missing LimitedReader on delegated ReadFrom")
	}
	data, err := io.ReadAll(src)
	if string(data) != "ab" || err != nil {
		log.Fatal("ReadFrom received wrong prefix")
	}
	return int64(len(data)), nil
}

func main() {
	failure := errors.New("test write error")
	var visible string
	full := writerFunc(func(p []byte) (int, error) { visible = string(p); return len(p), failure })
	if n, err := io.CopyN(full, strings.NewReader("abc"), 2); n != 2 || err != nil || visible != "ab" {
		log.Fatal("CopyN must report success after an exact write despite a simultaneous error")
	}
	good := writerFunc(func(p []byte) (int, error) { visible = string(p); return len(p), nil })
	if n, err := io.CopyN(good, strings.NewReader("ab"), 3); n != 2 || err != io.EOF || visible != "ab" {
		log.Fatal("an error-free short copy must report EOF")
	}
	partial := writerFunc(func(p []byte) (int, error) { visible = string(p); return 1, failure })
	if n, err := io.CopyN(partial, strings.NewReader("abc"), 3); n != 1 || err != failure || visible != "abc" {
		log.Fatal("an incomplete copy must preserve the explicit write error")
	}
	if n, err := io.CopyN(readerFrom{}, strings.NewReader("abc"), 2); n != 2 || err != nil {
		log.Fatal("CopyN must delegate to destination ReadFrom with a bounded source")
	}
	const rows = "2 2 3\n3 2 0\n3 1 3\n2 2 0\n"
	expected := []string{"2 ok", "2 EOF", "1 write", "2 ok"}
	for i, got := range check.LeanRows("godiff-io-copy-n", len(expected), strings.NewReader(rows)) {
		if got != expected[i] {
			log.Fatalf("copy result row %d = %q, want %q", i+1, got, expected[i])
		}
	}
	fmt.Println("Go and Lean passed four CopyN result controls.")
}
