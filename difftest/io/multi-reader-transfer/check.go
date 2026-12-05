package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/io/multi-reader-transfer/testdata/"
	if err := check.TestInPackage("io", "TestGoLeanMultiReaderTransfer", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var rows []string
	for size, combinations := 0, 1; size <= 3; size, combinations = size+1, 4*combinations {
		for code := range combinations {
			input.WriteByte('0')
			total, tag, remaining := 0, 0, 0
			for i, digits := 0, code; i < size; i, digits = i+1, digits/4 {
				count, err := digits%2, digits%4/2
				fmt.Fprintf(&input, " %d %d", count, err)
				if tag == 0 {
					total += count
					if err != 0 {
						tag, remaining = err, size-i
					}
				}
			}
			input.WriteByte(10)
			want := fmt.Sprintf("%d %d %d", total, tag, remaining)
			rows = append(rows, "32768 "+want+" | "+want)
		}
	}
	for i, got := range check.LeanRows("godiff-io-multi-reader-transfer", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d cases per multiReader transfer method matched in Go and Lean\n", len(rows))
}
