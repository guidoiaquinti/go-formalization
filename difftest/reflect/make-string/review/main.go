package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const bridge = "difftest/reflect/make-string/testdata/bridge_test.go"
	const fixture = "difftest/reflect/make-string/review/testdata/flags_test.go"
	if err := check.TestInPackage("reflect", "TestGoLeanReviewMakeString", bridge, fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 0 0 65 255\n1 1 128 0\n0 1 195 169\n1 0\n")
	want := []string{"0 152 0 65 255", "1 184 128 0", "0 184 195 169", "1 152"}
	for i, got := range check.LeanRows("godiff-reflect-make-string", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean makeString = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("4 independent reflect.makeString controls passed in Go and Lean")
}
