package main

import (
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type recorder struct {
	offsets []int64
}

func (r *recorder) WriteAt(p []byte, at int64) (int, error) {
	r.offsets = append(r.offsets, at)
	return len(p), nil
}

func main() {
	for _, base := range []int64{-19, 37} {
		sink := new(recorder)
		first := io.NewOffsetWriter(sink, base)
		second := io.NewOffsetWriter(sink, base)
		if first == second || len(sink.offsets) != 0 {
			log.Fatal("constructor reused wrapper or performed I/O")
		}
		if n, err := first.Write([]byte("ok")); n != 2 || err != nil {
			log.Fatalf("first write = (%d, %v)", n, err)
		}
		if n, err := second.WriteAt([]byte("x"), 3); n != 1 || err != nil {
			log.Fatalf("second write at = (%d, %v)", n, err)
		}
		if len(sink.offsets) != 2 || sink.offsets[0] != base || sink.offsets[1] != base+3 {
			log.Fatalf("unexpected writes for base %d: %v", base, sink.offsets)
		}
	}
	want := []string{"7 -19 -19", "11 37 37"}
	for i, got := range check.LeanRows("godiff-io-new-offset-writer", len(want), strings.NewReader("7 -19\n11 37\n")) {
		if got != want[i] {
			log.Fatalf("constructor control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Two constructor reviewer controls passed")
}
