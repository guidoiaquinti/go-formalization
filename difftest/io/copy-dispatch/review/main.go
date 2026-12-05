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

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

type writerTo struct {
	io.Reader
	writeTo func(io.Writer) (int64, error)
}

func (s writerTo) WriteTo(dst io.Writer) (int64, error) { return s.writeTo(dst) }

type readerFrom struct {
	io.Writer
	readFrom func(io.Reader) (int64, error)
}

func (d readerFrom) ReadFrom(src io.Reader) (int64, error) { return d.readFrom(src) }

func main() {
	writerErr, readerErr := errors.New("writer-to result"), errors.New("reader-from result")
	reads := []int{}
	source := readerFunc(func(b []byte) (int, error) {
		reads = append(reads, len(b))
		if len(b) == 3 {
			b[0] = 42
		}
		return 0, io.EOF
	})
	destination := writerFunc(func([]byte) (int, error) { log.Fatal("unexpected Write"); return 0, nil })
	wtCalls, rfCalls := 0, 0
	fastSrc := writerTo{source, func(dst io.Writer) (int64, error) { wtCalls++; return 11, writerErr }}
	fastDst := readerFrom{destination, func(src io.Reader) (int64, error) { rfCalls++; return 13, readerErr }}
	if n, err := io.Copy(fastDst, fastSrc); n != 11 || err != writerErr || wtCalls != 1 || rfCalls != 0 {
		log.Fatal("Copy must forward WriterTo result before ReaderFrom")
	}
	scratch := []byte{7, 8, 9}
	if n, err := io.CopyBuffer(fastDst, fastSrc, scratch); n != 11 || err != writerErr || wtCalls != 2 || rfCalls != 0 || scratch[0] != 7 {
		log.Fatal("CopyBuffer must forward WriterTo without touching scratch")
	}
	if n, err := io.CopyBuffer(fastDst, source, scratch); n != 13 || err != readerErr || rfCalls != 1 || len(reads) != 0 {
		log.Fatal("CopyBuffer must forward ReaderFrom without reading through scratch")
	}
	func() {
		defer func() {
			if p := recover(); p != "empty buffer in CopyBuffer" || wtCalls != 2 || rfCalls != 1 {
				log.Fatal("empty scratch must panic before fast path dispatch")
			}
		}()
		io.CopyBuffer(fastDst, fastSrc, []byte{})
	}()
	if n, err := io.Copy(destination, source); n != 0 || err != nil || len(reads) != 1 || reads[0] != 32768 {
		log.Fatal("Copy must perform an ordinary default-size Read")
	}
	if n, err := io.CopyBuffer(destination, source, nil); n != 0 || err != nil || len(reads) != 2 || reads[1] != 32768 {
		log.Fatal("CopyBuffer with nil scratch must perform an ordinary default-size Read")
	}
	if n, err := io.CopyBuffer(destination, source, scratch); n != 0 || err != nil || len(reads) != 3 || reads[2] != 3 || scratch[0] != 42 {
		log.Fatal("CopyBuffer must use the supplied scratch slice on the buffered route")
	}
	const rows = "1 1 3\n0 1 3\n1 1 0\n0 0 -1\n0 0 3\n"
	expected := []string{"WriterTo | WriterTo", "ReaderFrom | ReaderFrom", "WriterTo | panic", "buffer 32768 | buffer 32768", "buffer 32768 | buffer 3"}
	for i, got := range check.LeanRows("godiff-io-copy-dispatch", len(expected), strings.NewReader(rows)) {
		if got != expected[i] {
			log.Fatalf("copy dispatch row %d = %q, want %q", i+1, got, expected[i])
		}
	}
	fmt.Println("Go and Lean passed five copy dispatch controls.")
}
