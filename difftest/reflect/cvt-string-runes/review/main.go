package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const bridge = "difftest/reflect/cvt-string-runes/testdata/bridge_test.go"
	const fixture = "difftest/reflect/cvt-string-runes/review/testdata/decoding_test.go"
	if err := check.TestInPackage("reflect", "TestGoLeanReviewCvtStringRunes", bridge, fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 0\n1 0 240 159 170 191 65\n1 1 237 160 128 120\n0 0 240 159 65\n0 0 0 244 143 191 191\n")
	want := []string{"0 0 0 0", "1 0 0 0 129727 65", "1 1 0 0 65533 65533 65533 120", "0 0 0 0 65533 65533 65", "0 0 0 0 0 1114111"}
	for i, got := range check.LeanRows("godiff-reflect-cvt-string-runes", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean conversion = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("5 independent reflect.cvtStringRunes controls passed in Go and Lean")
}
