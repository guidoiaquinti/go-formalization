package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("go/types", "TestGoLeanTypesBtoi", "difftest/go/types/btoi/testdata/btoi_test.go"); err != nil {
		log.Fatal(err)
	}
	want := []string{"0", "1"}
	for i, got := range check.LeanRows("godiff-go-types-btoi", len(want), strings.NewReader("0\n1\n")) {
		if got != want[i] {
			log.Fatalf("input %d: Lean got %q, want %q", i, got, want[i])
		}
	}
	fmt.Println("go/types.btoi: both boolean inputs agree in Go and Lean")
}
