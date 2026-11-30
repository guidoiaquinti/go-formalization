package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/json/v2/typed-options/review/testdata/options_test.go"
	if err := check.TestInPackage("encoding/json/v2", "TestGoLeanTypedOptionsIndependent", fixture); err != nil {
		log.Fatal(err)
	}
	rows := []struct {
		input, want, alternative string
	}{
		{"-1 -1 0 0 0", "m:0|u:0|0|0|0:false|0:false|0:true|0:true", "m:0|u:0|0|0|0:false|0:false|0:false|0:false"},
		{"0 2 1 0 1", "m:1|u:0|1|0|0:true|2:true|1:true|0:true", "m:1|u:0|1|0|0:false|2:true|1:true|2:true"},
		{"3 0 0 2 0", "m:0|u:2|0|2|3:true|0:true|0:true|2:true", "m:0|u:2|0|2|3:true|0:true|3:true|2:true"},
		{"2 1 3 2 1", "m:3|u:2|3|2|2:true|1:true|3:true|2:true", "u:3|m:2|3|2|2:true|1:true|3:true|2:true"},
		{"-1 3 1 2 0", "m:1|u:2|1|2|0:false|3:true|1:true|2:true", "m:1|u:2|0|2|0:false|3:true|1:true|2:true"},
		{"1 -1 2 3 1", "m:2|u:3|2|3|1:true|0:false|2:true|3:true", "m:2|u:3|2|0|1:true|0:false|2:true|3:true"},
	}
	var wire bytes.Buffer
	for _, row := range rows {
		fmt.Fprintln(&wire, row.input)
	}
	for i, got := range check.LeanRows("godiff-jsonv2-typed-options", len(rows), &wire) {
		r := rows[i]
		if got != r.want || got == r.alternative {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, r.want, r.alternative)
		}
	}
	log.Printf("%d independent literal comparisons rejected %d alternate receipts", len(rows), len(rows))
}
