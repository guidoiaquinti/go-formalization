package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "0 1 -1 1 0 7\n2 2 7 2 3 7\n0 0 -1 0 0 4\n-1 0 -1 0 0 -1\n0 0 -1 -1 0 -1\n"
	want := []string{"true", "false", "true", "panic", "panic"}
	for i, got := range check.LeanRows("godiff-go-types-iface-pair-identical", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("pair row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d interface pair controls.\n", len(want))
}
