package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "0\n1 0 4\n5 0 2 0 2 1 4 0 1 1 2\n"
	want := []string{";0:-,-,-,-,-;0:-,-,-,-,-", "0;1:-,-,-,-,0;0:-,-,-,-,-", "0,0,0,1,1;2:-,1,0,-,-;2:-,-,1,-,0"}
	for i, got := range check.LeanRows("godiff-go-types-context-get-id", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("getID row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d context ID controls.\n", len(want))
}
