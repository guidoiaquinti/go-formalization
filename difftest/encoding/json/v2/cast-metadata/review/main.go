package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/json/v2/cast-metadata/review/testdata/cast_test.go"
	if err := check.TestInPackage("encoding/json/v2", "TestGoLeanCastMetadataIndependent", fixture); err != nil {
		log.Fatal(err)
	}
	type literal struct {
		input, want, mutant string
	}
	tests := []literal{
		{"9 1 1 2 0", "1|0|2|0|1|1|1|1|1|1|9", "0|0|-|0|0|0|0|1|1|1|9"},
		{"8 1 1 8 1", "1|0|2|0|0|1|0|1|1|1|8", "1|0|2|0|1|1|0|1|1|1|8"},
		{"13 1 1 2 0", "0|0|-|0|0|1|1|1|1|1|13", "1|0|2|0|0|1|1|1|1|1|13"},
		{"3 16 0 0 1", "0|1|-|0|0|1|0|1|1|1|3", "1|0|1|1|0|1|0|1|1|1|3"},
		{"3 12 0 1 0", "1|0|1|1|0|1|1|1|1|1|3", "1|0|1|0|0|1|1|1|1|1|3"},
		{"11 11 2 4 0", "1|2|0|0|0|0|0|1|1|1|11", "1|0|0|0|0|0|0|1|1|1|0"},
		{"10 2 21 8 0", "1|0|2|0|0|1|1|1|1|1|10", "1|0|2|0|0|1|0|1|1|1|10"},
		{"0 15 0 0 0", "1|0|1|1|0|1|0|1|1|1|0", "0|0|-|0|0|1|0|1|1|1|0"},
	}
	var wire bytes.Buffer
	for _, test := range tests {
		fmt.Fprintln(&wire, test.input)
	}
	for i, got := range check.LeanRows("godiff-jsonv2-cast-metadata", len(tests), &wire) {
		if r := tests[i]; got != r.want || got == r.mutant {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, r.want, r.mutant)
		}
	}
	log.Printf("%d independent literal comparisons rejected %d alternate receipts", len(tests), len(tests))
}
