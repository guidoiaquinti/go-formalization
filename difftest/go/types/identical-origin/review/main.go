package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "4 -1 4 -1\n4 -1 5 -1\n8 4 9 4\n8 4 8 5\n4 -1 8 4\n8 4 4 -1\n"
	want := []string{"true", "false", "true", "false", "true", "true"}
	for i, got := range check.LeanRows("godiff-go-types-identical-origin", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("origin row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d declaration identity controls.\n", len(want))
}
