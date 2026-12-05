package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "0 0\n0 1\n1 0\n1 1\n"
	want := []string{"false", "false", "true", "true"}
	for i, got := range check.LeanRows("godiff-runtime-function-info-valid", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("validity row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed all %d function-info presence controls.\n", len(want))
}
