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
		for _, capacity := range []int{-1, 0, 4095, 4096, 4097, 4100, 65536} {
			for _, length := range []int{0, max(0, capacity/4-1), capacity / 4, max(0, capacity)} {
				for _, scratch := range []int{-1, 0, 65535, 65536, 65537} {
					for strikes := range 5 {
						fmt.Fprintln(&input, entry, capacity, scratch, length, strikes, 17)
						out, aux, next, prev := capacity, scratch, 0, 17
						if scratch > 65536 {
							aux = -1
						}
						if capacity > 4096 && length < capacity/4 {
							if strikes == 4 {
								out, prev = -1, length
							} else {
								next = strikes + 1
							}
						}
						want = append(want, fmt.Sprintf("%d %d %d %d", out, aux, next, prev))
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-put-buffered-encoder", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanPutBufferedEncoder",
		"difftest/encoding/json/jsontext/put-buffered-encoder/testdata/pool_test.go"); err != nil {
		log.Fatal(err)
	}
}
