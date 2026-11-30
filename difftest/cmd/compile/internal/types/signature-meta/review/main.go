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
	V    [6]int
	Want string
}

func main() {
	rows := []fixture{
		{[6]int{1, 2, 2, 1, 1, 1}, "5:1|4:2,3|2:4,5|5:1,2,3,4,5|5:1,2,3|4:2,3,4,5|1|2|2|true|1|3|5"},
		{[6]int{0, 0, 2, 1, 0, 1}, "2:|2:|2:1,2|2:1,2|2:|2:1,2|0|0|2|false|0|0|2"},
		{[6]int{1, 0, 0, 1, 0, 0}, "1:1|0:|0:|1:1|1:1|0:|1|0|0|false|1|0|0"},
		{[6]int{0, 1, 0, 0, 0, 0}, "1:|1:1|0:|1:1|1:1|1:1|0|1|0|false|0|1|0"},
		{[6]int{0, 0, 0, 0, 0, 0}, "0:|0:|0:|0:|0:|0:|0|0|0|false|0|0|0"},
	}
	f, err := os.CreateTemp("", "golean-review-signature-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		v := row.V
		fmt.Fprintln(&input, v[0], v[1], v[2], v[3], v[4], v[5])
		must(enc.Encode(row))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_SIGNATURE_META", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanCompilerSignatureMeta", "difftest/cmd/compile/internal/types/signature-meta/testdata/signature_test.go"))
	var failures [13]int
	rejected := 0
	for i, got := range check.LeanRows("godiff-compiler-type-signature-meta", len(rows), &input) {
		fields, want := strings.Split(got, "|"), strings.Split(rows[i].Want, "|")
		if len(fields) != len(failures) {
			log.Fatalf("row %d has %d fields", i, len(fields))
		}
		for j := range fields {
			if fields[j] != want[j] {
				failures[j]++
				fmt.Printf("row %d field %d: got %q, want %q\n", i+1, j+1, fields[j], want[j])
			}
		}
		if i == 0 {
			// Wrong slice ranges, counts, variadic status and field identities
			// for the signature with one receiver, two parameters and two results.
			alternatives := [13]string{
				"5:", "4:1,2", "2:3,4", "5:2,3,4,5", "5:2,3", "4:1,2,3,4,5",
				"0", "3", "4", "false", "0", "2", "4",
			}
			for j, wrong := range alternatives {
				if fields[j] != wrong {
					rejected++
				}
			}
		}

	}
	fmt.Printf("%d literal signature cases, mismatches per declaration %v\n", len(rows), failures)
	if failures != [13]int{} || rejected != 13 {
		log.Printf("rejected %d altered projections, want 13", rejected)
		os.Exit(1)
	}
	fmt.Printf("Signature controls rejected %d altered projections\n", rejected)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
