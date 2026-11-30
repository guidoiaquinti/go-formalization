package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func whitespace(b int) bool { return b < 0 || b == 9 || b == 10 || b == 13 || b == 32 }

func main() {
	var wire bytes.Buffer
	var results, positions, at []string
	for buffered := -1; buffered < 256; buffered++ {
		for _, read := range [][2]int{{-1, -1}, {-1, 0}, {-1, 1}, {-1, 2}, {32, 0}, {32, 1}, {32, 2}, {'x', 0}, {'x', 1}, {'x', 2}} {
			code := 0
			switch {
			case !whitespace(buffered) || !whitespace(read[0]):
				code = 1
			case read[0] < 0 && read[1] == 2:
				code = 2
			}
			fmt.Fprintln(&wire, buffered, read[0], read[1])
			results = append(results, fmt.Sprintf("%t %d", code == 0, code))
			skipped := 0
			if whitespace(buffered) {
				if buffered >= 0 {
					skipped++
				}
				if read[0] == 32 {
					skipped++
				}
			}
			positions = append(positions, fmt.Sprintf("%d %d", skipped, code))
			switch code {
			case 0:
				at = append(at, "eof")
			case 1:
				at = append(at, fmt.Sprintf("data %d", 13+skipped))
			case 2:
				at = append(at, "read-error")
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-decoder-eof", len(results), bytes.NewReader(wire.Bytes())) {
		if got != results[i] {
			log.Fatalf("row %d: Lean %q, expected %q", i, got, results[i])
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-decoder-eof", len(positions), bytes.NewReader(wire.Bytes()), "whitespace") {
		if got != positions[i] {
			log.Fatalf("row %d: Lean position %q, expected %q", i, got, positions[i])
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-decoder-eof", len(at), &wire, "at") {
		if got != at[i] {
			log.Fatalf("row %d: Lean checkEOF result %q, expected %q", i, got, at[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanDecoderEOF", "difftest/encoding/json/jsontext/decoder-eof/testdata/eof_test.go"); err != nil {
		log.Fatal(err)
	}
}
