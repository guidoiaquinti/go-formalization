package main

import (
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

func main() {
	firstCalls := 0
	r := io.MultiReader(readerFunc(func(p []byte) (int, error) {
		firstCalls++
		p[0] = 'a'
		return 1, io.EOF
	}), strings.NewReader("b"))
	var buffer [2]byte
	for _, want := range []byte{'a', 'b'} {
		buffer[1] = 0xa5
		if n, err := r.Read(buffer[:1]); n != 1 || err != nil || buffer != [2]byte{want, 0xa5} {
			log.Fatalf("Read got (%d, %v, %x), want one byte %x and unchanged guard", n, err, buffer, want)
		}
	}
	if firstCalls != 1 {
		log.Fatalf("EOF reader called %d times", firstCalls)
	}
	const want = "1 0 1"
	for _, got := range check.LeanRows("godiff-io-multi-reader", 1, strings.NewReader("2 1 1 1 0\n")) {
		if got != want {
			log.Fatalf("positive EOF with a remaining reader: got %q, want %q", got, want)
		}
	}
}
