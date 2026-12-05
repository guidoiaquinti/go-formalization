package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "0 2 -1 52 3\n1 0 -2147483648 2147483647 255\n1 2 17 -13 9\n"
	want := []string{"0 0 0 0", "0 -2147483648 2147483647 255", "2 17 -13 9"}
	for i, got := range check.LeanRows("godiff-runtime-source-function-descriptor", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("source descriptor row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed all %d source descriptor controls.\n", len(want))
}
