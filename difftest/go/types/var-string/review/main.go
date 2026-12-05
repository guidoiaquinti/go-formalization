package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "-1\n1 1 1 1 88 0 -1\n1 2 0 1 88 1 112 -1\n1 -1 0 1 88 1 112 -1\n1 1 0 1 88 1 112 -1\n1 1 1 1 88 1 112 3 105 110 116\n"
	want := []string{"panic", "field X", "var X", "var X", "var p.X", "field p.X int"}
	for i, got := range check.LeanRows("godiff-go-types-var-string", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("variable row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d variable formatting controls.\n", len(want))
}
