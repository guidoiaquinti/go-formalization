package main

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	want := []string{"0", "1"}
	rows := check.LeanRows("godiff-internal-strconv-bool2", len(want), strings.NewReader("0\n1\n"))
	if !slices.Equal(rows, want) {
		log.Fatalf("Lean returned %v, want %v", rows, want)
	}
	if err := check.TestInPackage("internal/strconv", "TestGoLeanBool2",
		"difftest/internal/strconv/bool2/testdata/export_test.go",
		"difftest/internal/strconv/bool2/testdata/bool2_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Both Boolean inputs agree for three built-in and three defined Go types.")
}
