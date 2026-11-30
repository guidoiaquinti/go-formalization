package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	rows := []struct {
		word, bit int
		want      string
	}{
		{16384, 1, "0:16392,0:16400,0:16416,0:16640,0:16896,0:17408,0:24576,0:49152"},
		{65535, 0, "1:65527,1:65519,1:65503,1:65279,1:65023,1:64511,1:57343,1:32767"},
		{43690, 0, "1:43682,0:43690,1:43658,0:43690,1:43178,0:43690,1:35498,1:10922"},
		{21845, 1, "0:21853,1:21845,0:21877,1:21845,0:22357,1:21845,0:30037,0:54613"},
	}
	f, err := os.CreateTemp("", "golean-review-name-flags-*")
	must(err)
	defer os.Remove(f.Name())
	var input strings.Builder
	for _, r := range rows {
		_, err := fmt.Fprintf(f, "%d %d %s\n", r.word, r.bit, r.want)
		must(err)
		fmt.Fprintln(&input, r.word, r.bit)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_REVIEW_NAME_FLAGS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanReviewNameFlags", "difftest/cmd/compile/internal/ir/name-flags/review/testdata/flags_test.go"))
	var counts [16]int
	for i, got := range check.LeanRows("godiff-compiler-ir-name-flags", len(rows), strings.NewReader(input.String())) {
		fields, want := strings.FieldsFunc(got, delim), strings.FieldsFunc(rows[i].want, delim)
		if len(fields) != len(counts) {
			log.Fatalf("row %d got %d outputs", i, len(fields))
		}
		for j := range fields {
			if fields[j] != want[j] {
				counts[j]++
				fmt.Printf("row %d output %d: got %s, want %s\n", i+1, j+1, fields[j], want[j])
			}
		}
	}
	fmt.Printf("%d literal Name flag fixtures, mismatches %v\n", len(rows), counts)
	if counts != [16]int{} {
		os.Exit(1)
	}
}

func delim(r rune) bool { return r == ',' || r == ':' }

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
