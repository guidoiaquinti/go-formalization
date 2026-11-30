package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	X, Y int
	Want string
}

func main() {
	rows := []struct {
		row
		reject string
	}{
		{row{22, 23, "28:23"}, "9:23"},
		{row{24, 22, "17:24"}, "17:22"},
		{row{21, 30, "3:30"}, "3:21"},
		{row{30, 21, "3:21"}, "3:30"},
		{row{31, 21, "28:0"}, "31:31"},
		{row{32, 21, "32:21"}, "32:32"},
		{row{29, 29, "29:29"}, "0:0"},
		{row{29, 21, "29:0"}, "29:21"},
		{row{0, 29, "0:0"}, "29:29"},
		{row{35, 35, "35:35"}, "3:0"},
		{row{36, 3, "36:0"}, "3:3"},
		{row{33, 34, "33:0"}, "33:33"},
		{row{20, 25, "2:0"}, "2:25"},
		{row{25, 25, "18:25"}, "18:18"},
		{row{26, 21, "26:0"}, "26:21"},
	}

	f, err := os.CreateTemp("", "golean-default-numeric-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.row))
		fmt.Fprintln(&input, r.X, r.Y)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_DEFAULT_NUMERIC", f.Name()))
	must(os.Setenv("GOLEAN_DEFAULT_NUMERIC_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanDefaultNumeric", "difftest/go/types/default-numeric/testdata/default_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-default-numeric", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal default-numeric controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
