package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "4 9\n4 9 10 -1 20 30 -1 -1 -1\n4 4 10 -1 20 30 40 -1 4\n4 9 10 100 20 30 40 400 4 12 -1 22 32 42 -1 5\n"
	want := []string{"false:", "false:10,-,20,30,-,-,-", "true:11,10,21,30,41,40,4", "true:11,100,21,30,41,400,9;12,-,22,32,42,-,5"}
	for i, got := range check.LeanRows("godiff-go-types-replace-recv-type", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("receiver row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d receiver replacement controls.\n", len(want))
}
