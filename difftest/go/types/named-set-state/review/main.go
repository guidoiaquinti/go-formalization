package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/named-set-state/review/testdata/bits_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewNamedSetState", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 0\n1 0\n0 2147483648\n2147483648 1\n2147483649 1\n2863311530 1431655765\n")
	want := []string{"0", "1", "2147483648", "2147483649", "2147483649", "4294967295"}
	for i, got := range check.LeanRows("godiff-go-types-named-set-state", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean setState = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("6 independent Named.setState controls passed in Go and Lean")
}
