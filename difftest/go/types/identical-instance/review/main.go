package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "4 4 0 0\n4 4 2 2 1 2 2 1\n4 9 2 2 1 2 1 2\n4 4 1 2 1 1 2\n4 4 2 2 1 2 1 2\n"
	want := []string{"true", "false", "false", "false", "true"}
	for i, got := range check.LeanRows("godiff-go-types-identical-instance", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("instance row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d instance identity controls.\n", len(want))
}
