package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "-1 0 0 -1\n3 4 0 4 9 -7 0\n3 4 0 5 9 -7 0\n3 4 19 5 9 -7 0\n3 4 19 -1 9 -7 0\n"
	want := []string{"nil", "kept:4,0,9,-7,0", "new:5,3,9,-7,0", "new:5,19,9,-7,0", "nil typ"}
	for i, got := range check.LeanRows("godiff-go-types-subster-var", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("variable row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d variable substitution controls.\n", len(want))
}
