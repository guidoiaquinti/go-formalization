package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "8 1 0\n8 0 8\n8 1 2 0 3 2 2 0 4 0 8\n8 2 2 0 8 0 4\n7 1 2 0 3 2 2 0 4 0 8\n"
	want := []string{"false", "true", "true", "true", "false"}
	for i, got := range check.LeanRows("godiff-go-types-mentions", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("mentions row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d explicit leaf membership controls.\n", len(want))
}
