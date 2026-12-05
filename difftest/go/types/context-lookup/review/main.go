package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "1 5 2 3 4 0 5 9 2 3 4\n1 5 2 3 4 1 6 8 2 3 4 1 5 9 2 4 3 1 5 10 2 3 4 1 5 11 2 3 4\n1 5 1 3 1 5 12 2 3 4\n1 5 0 1 5 6 0\n"
	want := []string{"nil", "10", "nil", "6"}
	for i, got := range check.LeanRows("godiff-go-types-context-lookup", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("lookup row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d cache lookup controls.\n", len(want))
}
