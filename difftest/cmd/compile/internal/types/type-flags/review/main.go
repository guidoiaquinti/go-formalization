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
		{128, 1, "0:129,0:130,0:132,0:136,0:144,0:160,0:192"},
		{255, 0, "1:254,1:253,1:251,1:247,1:239,1:223,1:191"},
		{85, 0, "1:84,0:85,1:81,0:85,1:69,0:85,1:21"},
		{42, 1, "0:43,1:42,0:46,1:42,0:58,1:42,0:106"},
	}
	f, err := os.CreateTemp("", "golean-review-type-flags-*")
	must(err)
	defer os.Remove(f.Name())
	var input strings.Builder
	for _, r := range rows {
		_, err := fmt.Fprintf(f, "%d %d %s\n", r.word, r.bit, r.want)
		must(err)
		fmt.Fprintln(&input, r.word, r.bit)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_REVIEW_TYPE_FLAGS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanReviewTypeFlags", "difftest/cmd/compile/internal/types/type-flags/review/testdata/flags_test.go"))
	var counts, rejected [14]int
	for i, got := range check.LeanRows("godiff-compiler-type-flags", len(rows), strings.NewReader(input.String())) {
		fields, want := strings.FieldsFunc(got, delim), strings.FieldsFunc(rows[i].want, delim)
		if len(fields) != len(counts) {
			log.Fatalf("row %d got %d outputs", i, len(fields))
		}
		for j := range fields {
			if fields[j] != want[j] {
				counts[j]++
				fmt.Printf("row %d output %d: got %s, want %s\n", i+1, j+1, fields[j], want[j])
			}
			if i == 0 {
				// The first word has only the unrelated high bit set.
				// A nonzero-word getter and a no-op setter both give wrong results.
				wrong := "1"
				if j%2 == 1 {
					wrong = "128"
				}
				if fields[j] != wrong {
					rejected[j]++
				}
			}
		}
	}
	fmt.Printf("%d literal type flag fixtures, mismatches %v\n", len(rows), counts)
	if rejected != [14]int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1} {
		log.Fatalf("unexpected mutation counts %v", rejected)
	}
	fmt.Printf("Type flag controls rejected %v\n", rejected)
	if counts != [14]int{} {
		os.Exit(1)
	}
}

func delim(r rune) bool { return r == ',' || r == ':' }

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
