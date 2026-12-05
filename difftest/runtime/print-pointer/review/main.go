package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "64 0 0\n64 5 43981\n64 1 9223372036854775808\n32 -3 4294967295\n64 98 0\n"
	want := []string{"0x0", "0x0abcd", "0x8000000000000000", "0xffffffff", "0x" + strings.Repeat("0", 98)}
	for i, got := range check.LeanRows("godiff-runtime-print-pointer", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("pointer row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d pointer carrier controls.\n", len(want))
}
