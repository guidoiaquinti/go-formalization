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
		for reader := range 4 {
			for hit := range 2 {
				for _, capacity := range []int{-1, 0, 32} {
					for _, changes := range [][]int{nil, {1, 3}, {1, 0, 3, 2}} {
						fmt.Fprint(&input, entry, " ", reader, " ", hit, " ", capacity)
						dup, utf8 := false, false
						for _, c := range changes {
							fmt.Fprint(&input, " ", c)
							if c < 2 {
								dup = c == 1
							} else {
								utf8 = c == 3
							}
						}
						fmt.Fprintln(&input)
						id, retained := 2, capacity
						if reader >= 2 {
							id, retained = 1, -1
						}
						if hit == 0 {
							id += 2
							retained = -1
						}
						want = append(want, fmt.Sprintf("%d %d %d 0 0 1 %t %t", id, retained, reader, dup, utf8))
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-get-streaming-decoder", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanGetStreamingDecoder",
		"difftest/encoding/json/jsontext/get-streaming-decoder/testdata/pool_test.go"); err != nil {
		log.Fatal(err)
	}
}
