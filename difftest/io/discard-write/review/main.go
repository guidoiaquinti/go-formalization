package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	backing := []byte{17, 0, 255, 195, 169, 99}
	wantBacking := bytes.Clone(backing)
	middle := backing[1:5]
	if n, err := io.Discard.Write(middle); n != 4 || err != nil || !bytes.Equal(backing, wantBacking) {
		log.Fatalf("discard.Write returned (%d, %v) with backing bytes %v", n, err, backing)
	}
	if n, err := io.Discard.Write(middle[:0]); n != 0 || err != nil || !bytes.Equal(backing, wantBacking) {
		log.Fatalf("empty write returned (%d, %v) with backing bytes %v", n, err, backing)
	}
	want := []string{"4 true", "0 true"}
	for i, got := range check.LeanRows("godiff-io-discard-write", len(want), strings.NewReader("0 0 255 195 169\n0\n")) {
		if got != want[i] {
			log.Fatalf("discard.Write control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Two discard.Write controls passed")
}
