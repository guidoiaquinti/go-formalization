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
		fmt.Fprintln(&input, entry, -1, -1, -1)
		want = append(want, "panic")
		capacities := []int{-1, 0, 1, 65535, 65536, 65537}
		for writer := range 4 {
			for _, output := range capacities {
				for _, scratch := range capacities {
					fmt.Fprintln(&input, entry, writer, output, scratch)
					out, aux := output, scratch
					borrowed := writer >= 2
					if borrowed || out > 65536 {
						out = -1
					}
					if aux > 65536 {
						aux = -1
					}
					want = append(want, fmt.Sprintf("%t %d %d false", borrowed, out, aux))
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-put-streaming-encoder", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanPutStreamingEncoder",
		"difftest/encoding/json/jsontext/put-streaming-encoder/testdata/pool_test.go"); err != nil {
		log.Fatal(err)
	}
}
