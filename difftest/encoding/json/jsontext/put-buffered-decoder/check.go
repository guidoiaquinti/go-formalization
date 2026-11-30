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
	for exported := range 2 {
		fmt.Fprintln(&input, exported, 0, 0, 0)
		want = append(want, "panic")
		for mode := 1; mode <= 4; mode++ {
			for reader := range 3 {
				for _, offset := range []int{-9, 0, 91} {
					fmt.Fprintln(&input, exported, mode, reader, offset)
					want = append(want, fmt.Sprintf("true %d %d", reader, offset))
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-put-buffered-decoder", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanPutBufferedDecoder",
		"difftest/encoding/json/jsontext/put-buffered-decoder/testdata/pool_test.go"); err != nil {
		log.Fatal(err)
	}
}
