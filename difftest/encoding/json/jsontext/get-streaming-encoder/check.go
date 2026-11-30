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
		for writer := range 4 {
			for hit := range 2 {
				for _, capacity := range []int{-1, 0, 32} {
					for mode := range 3 {
						fmt.Fprintln(&input, entry, writer, hit, capacity, mode)
						id, retained := 2, max(0, capacity)
						if hit == 0 {
							retained = 0
						}
						if writer >= 2 {
							id, retained = 1, 0
						}
						if writer == 2 {
							retained = 29
						}
						if hit == 0 {
							id += 2
						}
						want = append(want, fmt.Sprintf("%d %d %d 0 1 %t %t", id, writer, retained, mode != 0, mode == 1))
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-get-streaming-encoder", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanGetStreamingEncoder",
		"difftest/encoding/json/jsontext/get-streaming-encoder/testdata/pool_test.go"); err != nil {
		log.Fatal(err)
	}
}
