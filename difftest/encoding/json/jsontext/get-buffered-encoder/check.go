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
		for _, capacity := range []int{-1, 0, 1, 81} {
			for _, previous := range []int{0, 1, 62, 63, 64, 65, 127, 128, 4095, 4096, 65535, 65536} {
				for mode := range 3 {
					fmt.Fprintln(&input, entry, capacity, previous, mode)
					n := capacity
					if n < 0 {
						n = 64
						for n <= previous {
							n *= 2
						}
					}
					want = append(want, fmt.Sprintf("%d 0 0 1 %t %t", n, mode != 0, mode == 1))
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-get-buffered-encoder", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanGetBufferedEncoder",
		"difftest/encoding/json/jsontext/get-buffered-encoder/testdata/pool_test.go"); err != nil {
		log.Fatal(err)
	}
}
