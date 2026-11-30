package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/json/v2/string-pool/review/testdata/pool_test.go"
	if err := check.TestInPackage("encoding/json/v2", "TestGoLeanStringPoolIndependent", fixture); err != nil {
		log.Fatal(err)
	}
	type witness struct {
		input, want, alternative string
	}
	rows := []witness{
		{"5 1 5 0 0 0", "false:5:5:0:1|false:1:5:", "false:5:5:|false:1:5:"},
		{"6 1 2 0 0 0", "false:2:6:0:1,5:6|false:1:6:5:6", "false:2:6:0:1,5:6|false:1:6:"},
		{"6 5 7 0 0 0", "false:7:7:|false:5:6:5:6", "false:7:7:0:1,5:6|false:5:6:5:6"},
		{"0 0 0 0 0 0", "false:0:0:|false:0:0:", "true:0:0:|true:0:0:"},
		{"0 0 0 0 1 0", "true:0:0:|true:0:0:", "false:0:0:|false:0:0:"},
		{"1024 1024 0 1 0 0", "true:0:0:|false:1024:1024:", "true:0:0:|true:0:0:"},
		{"1025 1025 1 1 0 0", "false:1:1:|true:0:0:", "false:1:1:|false:1025:1025:"},
	}
	var wire bytes.Buffer
	for _, row := range rows {
		fmt.Fprintln(&wire, row.input)
	}
	for i, got := range check.LeanRows("godiff-jsonv2-string-pool", len(rows), &wire) {
		row := rows[i]
		if got != row.want || got == row.alternative {
			log.Fatalf("row %d: got %q, want %q, rejected %q", i, got, row.want, row.alternative)
		}
	}
	log.Printf("%d independent Lean comparisons rejected %d alternate receipts", len(rows), len(rows))
}
