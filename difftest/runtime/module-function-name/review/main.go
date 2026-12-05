package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "0 65 0\n1 0 0 65 0\n2 0 65 206 187 0 90 0\n1 0 65 0 90 0\n"
	want := []string{"name:", "name:", "name:206,187", "name:65"}
	for i, got := range check.LeanRows("godiff-runtime-module-function-name", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("name table row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed all %d name-table byte controls.\n", len(want))
}
