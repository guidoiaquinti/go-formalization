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
	for entry, secondCount := range []int{4, 1} {
		for first := range 4 {
			for second := range secondCount {
				multi, colon, indent := 0, 0, 0
				if first == 1 || first == 2 {
					multi, indent = 1, 1
				}
				if first == 1 || first == 3 {
					colon = 1
				}
				switch second {
				case 1:
					multi = 1
				case 2:
					multi = 0
				case 3:
					colon = 0
				}
				for result := range 3 {
					fmt.Fprintln(&input, entry, first, second, result)
				}
				want = append(want, "false|42", fmt.Sprintf("true|%d %d 1 %d", multi, colon, indent), "write error")
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-value-format-internal", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanValueFormatInternal",
		"difftest/encoding/json/jsontext/value-format-internal/testdata/format_test.go"); err != nil {
		log.Fatal(err)
	}
}
