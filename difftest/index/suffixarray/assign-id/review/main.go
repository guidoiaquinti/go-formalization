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
	Text          []byte
	Starts, Order []int
	Want          string
}

func main() {
	rows := []fixture{
		{nil, nil, nil, "0:91,92"},
		{[]byte("aaaa"), nil, nil, "0:0,0,0,0,91,92"},
		{[]byte("bababa"), []int{1, 3}, []int{3, 1}, "2:2,1,0,0,3,1,91,92"},
		{[]byte("babababa"), []int{1, 3, 5}, []int{5, 3, 1}, "2:2,2,1,0,0,5,3,1,91,92"},
		{[]byte("dadbdada"), []int{1, 3, 5}, []int{5, 1, 3}, "3:2,3,1,0,0,5,1,3,91,92"},
		{[]byte("zaaaaaaazaaaaaaazaaaaaaaz"), []int{1, 9, 17}, []int{17, 9, 1},
			"2:2,0,0,0,2,0,0,0,1," + strings.Repeat("0,", 13) + "17,9,1,91,92"},
		{[]byte("zaaaaaabzaaaaaaczaaaaaabz"), []int{1, 9, 17}, []int{17, 1, 9},
			"3:2,0,0,0,3,0,0,0,1," + strings.Repeat("0,", 13) + "17,1,9,91,92"},
	}
	f, err := os.CreateTemp("", "golean-review-lms-assign-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		row.Want = strings.Repeat(row.Want+"|", 3) + row.Want
		must(enc.Encode(row))
		fmt.Fprint(&input, len(row.Text))
		for _, b := range row.Text {
			fmt.Fprint(&input, " ", b)
		}
		for _, pos := range row.Order {
			fmt.Fprint(&input, " ", pos)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_ASSIGN_ID", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanAssignID", "difftest/index/suffixarray/assign-id/testdata/assign_test.go"))
	var failures [4]int
	for i, got := range check.LeanRows("godiff-suffixarray-assign-id", len(rows), &input) {
		fields := strings.Split(got, "|")
		if len(fields) != len(failures) {
			log.Fatalf("row %d got %d fields", i, len(fields))
		}
		for j, field := range fields {
			if field != rows[i].Want {
				failures[j]++
				fmt.Printf("row %d field %d: got %q, want %q\n", i+1, j+1, field, rows[i].Want)
			}
		}
	}
	fmt.Printf("%d literal LMS fixtures, mismatches per declaration %v\n", len(rows), failures)
	if failures != [4]int{} {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
