package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "0 0\n0 4 0\n0 5 0\n2 1 2 2 2 1 8 2 1\n1 1 1 8 6 1 2 2 1\n1 1 2 1 7 2 2 1\n"
	want := []string{"nil typ", "true:4,1,0", "nil typ", "true:2,2", "true:6,1,2,1,8", "false:7,2,2,1"}
	for i, got := range check.LeanRows("godiff-go-types-subster-typ", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("type row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d type substitution controls.\n", len(want))
}
