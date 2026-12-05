package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "0 9 10 15 65\n1 -1 10 15 65\n1 9 -1 15 65\n1 15 10 15 65\n1 14 410 15 65 66\n1 0 713 1 63\n"
	want := []string{"0:63", "0:63", "0:63", "0:63", "410:65,66", "713:63"}
	for i, got := range check.LeanRows("godiff-runtime-function-line-lookup", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("line lookup row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed all %d function line lookup controls.\n", len(want))
}
