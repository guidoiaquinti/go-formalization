package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "0 0 1 1 88\n0 1 1 1 88\n1 3 3 -1 1 88 1 89\n1 2 2 -1 -1\n0 0 0\n1 2 2 1 90 1 89\n"
	want := []string{"0:panic:arity", "1:panic:context", "2:1:X", "2:-1", "0:-1", "1:0:Z"}
	for i, got := range check.LeanRows("godiff-go-types-checker-verify", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("verification row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d constraint verification controls.\n", len(want))
}
