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
	for n := range 5 {
		count := 1 << (2 * n)
		for range count {
			for mode, result := range []string{fmt.Sprintf("eof %d", n), "value", "ok", "trailing"} {
				fmt.Fprintln(&input, mode, 0, n)
				want = append(want, result)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-check-valid", len(want), &input) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json", "TestGoLeanCheckValid",
		"difftest/encoding/json/check-valid/testdata/valid_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d checkValid cases passed\n", len(want))
}
