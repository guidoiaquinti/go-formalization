package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "0 0 65535\n1 17 65535 65\n2 5 7 11 19 23\n3 0 28 0 511 8192\n"
	want := []string{"0", "65535", "11", "511"}
	for i, got := range check.LeanRows("godiff-runtime-pcdata-start", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("PC data row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed all %d PC data lookup controls.\n", len(want))
}
