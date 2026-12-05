package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "0 -1 0 0 0 0 7 11 2 0\n0 99 5 7 0 0 1 4 5 0 0 2 6 5 1 8\n1 99 5 7 2 9 8 0 1 4 5 0 1 2 6 3 1 8\n"
	want := []string{"panic:7,11,2,:", "4:1,4,5,;2,6,5,8:", "99:1,4,5,:2,6,3,8;7,99,5,9.8"}
	for i, got := range check.LeanRows("godiff-go-types-context-update", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("update row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d cache update controls.\n", len(want))
}
