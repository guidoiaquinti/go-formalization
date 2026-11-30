package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	var want []string
	for entry := range 2 {
		fmt.Fprintln(&input, entry, -1, -1)
		want = append(want, "panic")
		for reader := range 4 {
			for _, capacity := range []int{-1, 0, 1, 65535, 65536, 65537} {
				fmt.Fprintln(&input, entry, reader, capacity)
				bufferPool := reader >= 2
				retained := capacity
				if bufferPool || capacity > 65536 {
					retained = -1
				}
				want = append(want, fmt.Sprintf("%t %d false", bufferPool, retained))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-put-streaming-decoder", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanPutStreamingDecoder",
		"difftest/encoding/json/jsontext/put-streaming-decoder/testdata/pool_test.go"); err != nil {
		log.Fatal(err)
	}
}
