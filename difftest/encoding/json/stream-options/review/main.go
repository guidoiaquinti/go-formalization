package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Flags                      [7]bool
	Tail, Prefix, Indent, Want string
}

func main() {
	rows := []struct {
		fixture
		field       int
		alternative string
	}{
		{fixture{[7]bool{}, "  ,", "", "", "0|11|11|11|00|||32,32,44|1"}, 0, "1"},
		{fixture{[7]bool{true}, "", "", "", "1|11|11|11|00||||1"}, 1, "10"},
		{fixture{[7]bool{true, true}, "[", ">", "\x00", "1|11|10|11|00|62|0|91|1"}, 2, "11"},
		{fixture{[7]bool{false, false, true}, "\t", "", "", "0|11|11|10|00|||9|1"}, 3, "11"},
		{fixture{[7]bool{false, false, false, true, false}, "", "", "", "0|11|11|11|01||||1"}, 4, "11"},
		{fixture{[7]bool{false, false, false, true, true}, "", "\xff", "\t\x00", "0|11|11|11|10|255|9,0||1"}, 5, "9,0"},
		{fixture{[7]bool{false, false, false, false, true}, " \xff", "p", "i", "0|11|11|11|11|112|105|32,255|1"}, 7, "255"},
		{fixture{[7]bool{false, false, false, false, false, true, false}, " \t:", "", "", "0|11|11|11|00|||32,9,58|3"}, 8, "4"},
		{fixture{[7]bool{false, false, false, false, false, false, true}, " \t:", "", "", "0|11|11|11|00|||32,9,58|4"}, 8, "3"},
		{fixture{[7]bool{true, true, true, true, true, true, true}, " \r\n\t", "", "", "1|11|10|10|10|||32,13,10,9|1"}, 8, "5"},
		{fixture{[7]bool{false, false, false, false, false, false, true}, "\v,", "", "", "0|11|11|11|00|||11,44|1"}, 8, "3"},
	}
	f, err := os.CreateTemp("", "golean-json-stream-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprint(&input, 0)
		for _, flag := range row.Flags {
			bit := 0
			if flag {
				bit = 1
			}
			fmt.Fprint(&input, " ", bit)
		}
		for _, part := range []string{row.Tail, row.Prefix, row.Indent} {
			fmt.Fprint(&input, " -2")
			for _, b := range []byte(part) {
				fmt.Fprint(&input, " ", b)
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_JSON_STREAM_OPTIONS", f.Name()))
	const base = "difftest/encoding/json/stream-options/"
	must(check.TestInPackage("encoding/json", "TestGoLeanJSONStreamOptionsIndependent", base+"testdata/stream_options_test.go", base+"review/testdata/public_test.go"))
	for i, got := range check.LeanRows("godiff-json-stream-options", len(rows), &input) {
		row := rows[i]
		if got != row.Want || strings.Split(got, "|")[row.field] == row.alternative {
			log.Fatalf("row %d: got %q, want %q, alternative field %d=%q", i, got, row.Want, row.field, row.alternative)
		}
	}
	log.Printf("%d literal native and Lean rows rejected %d alternatives, plus three direct stream cases", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
