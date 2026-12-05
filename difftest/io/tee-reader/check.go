package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/io/tee-reader/testdata/"
	if err := check.TestInPackage("io", "TestGoLeanTeeReader", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var rows []string
	for reader := range 4 {
		for writer := range 4 {
			want := fmt.Sprintf("%d %d", reader, writer)
			fmt.Fprintln(&input, want)
			rows = append(rows, want)
		}
	}
	for i, got := range check.LeanRows("godiff-io-tee-reader", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d TeeReader endpoint profiles matched in Go and Lean\n", len(rows))
}
