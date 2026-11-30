package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/json/v2/indirect/review/testdata/indirect_test.go"
	if err := check.TestInPackage("encoding/json/v2", "TestGoLeanIndirectIndependent", fixture); err != nil {
		log.Fatal(err)
	}
	rows := []struct {
		input, want, alternative string
	}{
		{"0 1 1 0 0 0", "root:true:false:false:0:true:true|number:false:true:true:73:true:true", "root:true:false:false:0:true:true|number:true:false:false:73:true:true"},
		{"1 0 1 1 0", "root:true:true:true:0:true:false|nil leaf:true:true:true:0:true:false", "root:true:true:true:0:true:false|leaf:false:true:true:0:true:true"},
		{"1 0 1 1 0 1", "root:true:true:true:0:true:false|boolean:false:true:true:0:true:true", "root:true:true:true:0:true:false|boolean:true:true:true:0:true:true"},
		{"1 0 1 0 0 1", "root:true:true:true:0:true:false|invalid:false:false:false:0:true:false", "root:true:true:true:0:true:false|boolean:false:true:true:0:true:true"},
		{"4 0 1 1", "root:false:true:true:0:true:false|nil root:true:true:true:0:false:false", "root:false:true:true:0:true:false|root:false:true:true:0:true:false"},
		{"4 0 1 1 0 0", "root:false:true:true:0:true:false|number:false:true:true:0:true:true", "root:false:true:true:0:true:false|number:false:true:true:73:true:true"},
		{"3 0 1 1 1", "invalid:false:false:false:0:false:false|invalid:false:false:false:0:false:false", "root:false:true:true:0:true:false|number:false:true:true:0:true:false"},
		{"6 0 1 1 0", "invalid:true:false:false:0:false:false|invalid:true:false:false:0:false:false", "invalid:false:false:false:0:false:false|invalid:false:false:false:0:false:false"},
	}
	var wire bytes.Buffer
	for _, row := range rows {
		fmt.Fprintln(&wire, row.input)
	}
	for i, got := range check.LeanRows("godiff-jsonv2-indirect", len(rows), &wire) {
		r := rows[i]
		if got != r.want || got == r.alternative {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, r.want, r.alternative)
		}
	}
	log.Printf("%d independent literal rows rejected %d alternatives", len(rows), len(rows))
}
