package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "0 0 0 -1 -1\n1 0 0 -1 -1\n0 1 1 3 -1 3 9\n0 1 2 3 -1 3 9\n0 1 2 3 -1 3 -1\n0 1 0 5 7 3 9\n0 1 0 -1 -1 3 9\n"
	want := []string{"assertion failed", "nil", "3", "9", "3", "7", "nil typ"}
	for i, got := range check.LeanRows("godiff-go-types-checker-subst", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("substitution row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d substitution branch controls.\n", len(want))
}
