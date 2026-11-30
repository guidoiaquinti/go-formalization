package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Data             []byte
	Nil              bool
	Threshold, Limit int
	Want             string
}

func main() {
	rows := []fixture{
		{nil, true, 0, -7, "32||||nil|nil|nil|nil|nil"},
		{[]byte{}, false, -1, 0, "64||||nil|nil|nil|nil|nil"},
		{[]byte("aaaa"), false, 4, 1, "32|3,2,1,0|3,2,1,0|3,2,1,0|0:4|3:4|2:4|nil|1:4"},
		{[]byte("aaaa"), false, 3, 2, "64|3,2,1,0|3,2,1,0|3,2,1,0|0:4|2:3,3:4|0:2,2:4|nil|0:4"},
		{[]byte{'a', 'b', 'a', 0, 255}, false, 5, -7, "32|3,2,0,1,4|3,2,0,1,4|3,2,0,1,4|0:3|0:1,2:3|nil|0:2|0:3"},
		{[]byte{255, 0, 255}, false, 2, 9, "64|1,2,0|1,2,0|1,2,0|nil|nil|nil|nil|nil"},
		{[]byte("ab"), false, 2, 0, "32|0,1|0,1|0,1|nil|nil|nil|nil|nil"},
	}
	f, err := os.CreateTemp("", "golean-review-suffix-query-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row))
		nilData := 0
		if row.Nil {
			nilData = 1
		}
		fmt.Fprint(&input, strconv.IntSize, " ", row.Threshold, " ", nilData, " ", row.Limit)
		for _, b := range row.Data {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_CONSTRUCT_QUERY", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanSuffixConstructQuery", "difftest/index/suffixarray/construct-query/testdata/query_test.go"))
	var failures [9]int
	for i, got := range check.LeanRows("godiff-suffixarray-construct-query", len(rows), &input) {
		fields, want := strings.Split(got, "|"), strings.Split(rows[i].Want, "|")
		if len(fields) != len(failures) {
			log.Fatalf("row %d got %d fields", i, len(fields))
		}
		for j := range fields {
			if fields[j] != want[j] {
				failures[j]++
				fmt.Printf("row %d field %d: got %q, want %q\n", i+1, j+1, fields[j], want[j])
			}
		}
	}
	fmt.Printf("%d literal suffix-array cases, mismatches per output %v\n", len(rows), failures)
	if failures != [9]int{} {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
