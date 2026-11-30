package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/json/v2/pointer-tracking/review/testdata/pointer_test.go"
	if err := check.TestInPackage("encoding/json/v2", "TestGoLeanPointerTrackingIndependent", fixture); err != nil {
		log.Fatal(err)
	}
	rows := []struct {
		input, want, alternative string
	}{
		{"2 0 1 1", "true:0|false:false:1|true:false:1|false:0|false:false:1|false:0|false:false:1", "false:0|false:false:1|true:false:1|false:0|false:false:1|false:0|false:false:1"},
		{"3 6 7 8", "false:0|false:false:1|true:false:1|false:1|true:false:1|false:0|false:false:1", "false:0|false:false:1|false:false:2|false:2|true:false:2|false:1|true:false:1"},
		{"0 6 8 6", "true:0|false:false:1|false:false:2|false:1|false:false:2|false:1|true:false:1", "true:0|false:false:1|true:false:1|false:0|false:false:1|false:0|false:false:1"},
		{"1 6 10 6", "false:0|false:false:1|false:false:2|false:1|false:false:2|false:1|true:false:1", "false:0|false:false:1|true:false:1|false:0|false:false:1|false:0|false:false:1"},
		{"2 4 5 5", "true:0|false:false:1|false:false:2|false:1|true:false:1|false:0|false:false:1", "true:0|false:false:1|true:false:1|false:0|false:false:1|false:0|false:false:1"},
		{"3 12 13 11", "false:0|false:false:1|false:false:2|false:2|true:false:2|false:1|true:false:1", "false:0|false:false:1|false:false:2|false:0|false:false:1|false:0|false:false:1"},
		{"0 6 9 8", "true:0|false:false:1|false:false:2|false:2|true:false:2|false:1|true:false:1", "true:0|false:false:1|true:false:1|false:1|true:false:1|false:0|false:false:1"},
		{"0 11 11 11", "true:0|false:false:1|true:false:1|false:0|false:false:1|false:0|false:false:1", "true:0|false:true:0|false:true:0|true:0|false:true:0|true:0|false:true:0"},
	}
	var wire bytes.Buffer
	for _, row := range rows {
		fmt.Fprintln(&wire, row.input)
	}
	for i, got := range check.LeanRows("godiff-jsonv2-pointer-tracking", len(rows), &wire) {
		r := rows[i]
		if got != r.want || got == r.alternative {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, r.want, r.alternative)
		}
	}
	log.Printf("%d independent literal rows rejected %d alternatives", len(rows), len(rows))
}
