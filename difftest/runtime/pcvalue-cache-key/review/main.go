package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "8 7\n8 8\n8 15\n8 16\n4 4\n8 18446744073709551615\n"
	want := []string{"0", "1", "1", "0", "1", "1"}
	for i, got := range check.LeanRows("godiff-runtime-pcvalue-cache-key", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("cache key row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed all %d cache key controls.\n", len(want))
}
