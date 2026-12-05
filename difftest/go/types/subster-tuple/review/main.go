package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "-1 0 -1\n3 0 -1\n3 3 4 5 4 0 5 0\n3 3 4 5 4 9 0 8\n3 3 4 5 4 9 -1 8\n"
	want := []string{"nil", "kept:", "kept:4,5,4", "new:9,5,8", "nil typ"}
	for i, got := range check.LeanRows("godiff-go-types-subster-tuple", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("tuple row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d tuple substitution controls.\n", len(want))
}
