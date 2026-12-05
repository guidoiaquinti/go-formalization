package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "0 0 0 1 0 65 0\n1 0 0 1 4294967295 65 0\n1 0 0 1 0 65 0 66 0\n1 1 0 2 0 2 65 0 206 187 0\n1 1 1 3 0 2 5 65 0 206 187 0 0 99 0\n"
	want := []string{"name:63", "name:63", "name:65", "name:206,187", "name:"}
	for i, got := range check.LeanRows("godiff-runtime-function-file", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("filename row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed all %d function filename controls.\n", len(want))
}
