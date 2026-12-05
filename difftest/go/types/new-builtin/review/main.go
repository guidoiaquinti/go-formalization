package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const input = "-1\n0\n17\n27\n28\n29\n"
	want := []string{"panic", "0:append:true:true:0:true:0:0:true", "17:recover:true:true:0:true:0:0:true", "27:trace:true:true:0:true:0:0:true", "panic", "panic"}
	for i, got := range check.LeanRows("godiff-go-types-new-builtin", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("builtin row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Lean passed %d builtin boundary controls.\n", len(want))
}
