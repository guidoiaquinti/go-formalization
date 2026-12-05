package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "0 2 65 66 99\n1 2 65 66 99 91 103 111 46 115 104 97 112 101 93\n1 1 88\n1 0 89\n0 0\n"
	want := []string{"name:65,66", "name:99,91,103,111,46,115,104,97,112,101,93", "name:", "name:89", "name:"}
	for i, got := range check.LeanRows("godiff-runtime-frame-symbol-name", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("symbol row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed all %d frame symbol controls.\n", len(want))
}
