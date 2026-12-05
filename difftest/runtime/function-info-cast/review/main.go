package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "0 0\n0 1\n9 0\n9 1\n4294967297 0\n4294967297 1\n"
	want := []string{"0", "0", "9", "9", "4294967297", "4294967297"}
	for i, got := range check.LeanRows("godiff-runtime-function-info-cast", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("cast row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed all %d function-info identity controls.\n", len(want))
}
