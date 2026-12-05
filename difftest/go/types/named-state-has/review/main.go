package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/named-state-has/review/testdata/overlap_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewNamedStateHas", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 0\n0 1\n1 0\n2147483648 1\n2147483648 2147483649\n2147483649 1\n2863311530 1431655765\n")
	want := []string{"false", "false", "false", "false", "true", "true", "false"}
	for i, got := range check.LeanRows("godiff-go-types-named-state-has", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean stateHas = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("7 independent Named.stateHas controls passed in Go and Lean")
}
