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
	Object, Underlying, Symbol, Position int
	Want                                 string
}

func main() {
	rows := []fixture{
		{0, 0, 2, 2, "0/0/0:0/0:0"},
		{0, 1, 1, 1, "0/1/0:0/0:0"},
		{1, 1, 0, 0, "1/1/0:1/0:1"},
		{2, 2, 1, 2, "2/2/1:1/2:1"},
		{1, 3, 2, 1, "1/3/2:1/1:1"},
	}
	f, err := os.CreateTemp("", "golean-review-type-links-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r))
		fmt.Fprintln(&input, r.Object, r.Underlying, r.Symbol, r.Position)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TYPE_OBJECT_LINKS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanTypeLinks", "difftest/cmd/compile/internal/types/object-links/testdata/links_test.go"))
	var counts [4]int
	var mutations int
	for i, got := range check.LeanRows("godiff-compiler-type-object-links", len(rows), &input) {
		fields, want := strings.Split(got, "/"), strings.Split(rows[i].Want, "/")
		if len(fields) != len(counts) {
			log.Fatalf("row %d got %d fields", i+1, len(fields))
		}
		for j := range fields {
			if fields[j] != want[j] {
				counts[j]++
				fmt.Printf("row %d field %d: got %s, want %s\n", i+1, j+1, fields[j], want[j])
			}
		}
		for _, m := range []struct {
			row, column int
			alternative string
		}{
			{4, 0, "0"},   // drop the stored object identity
			{4, 1, "1"},   // return the object identity as the underlying type
			{0, 2, "2:1"}, // read the supplied symbol without a backing object
			{0, 3, "2:1"}, // read the supplied position without a backing object
		} {
			if i == m.row && fields[m.column] != m.alternative {
				mutations++
			}
		}
	}
	fmt.Printf("%d literal object-link fixtures, mismatches %v\n", len(rows), counts)
	if mutations != 4 {
		log.Fatalf("unexpected mutation count %d", mutations)
	}
	fmt.Printf("Object link controls rejected %d altered observations\n", mutations)
	if counts != [4]int{} {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
