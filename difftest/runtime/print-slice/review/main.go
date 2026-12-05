package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "64 0 0 0 0\n64 5 0 17 43981\n64 1 11 123 9223372036854775808\n32 -3 2 2 4294967295\n64 98 0 0 0\n"
	want := []string{"[0/0]0x0", "[0/17]0x0abcd", "[11/123]0x8000000000000000", "[2/2]0xffffffff", "[0/0]0x" + strings.Repeat("0", 98)}
	for i, got := range check.LeanRows("godiff-runtime-print-slice", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("slice row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d slice formatting controls.\n", len(want))
}
