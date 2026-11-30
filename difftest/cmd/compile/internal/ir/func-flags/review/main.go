package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	rows := []struct {
		flags uint16
		want  string
	}{
		{0, "0000000000"},
		{0x0001, "1000000000"},
		{0x0002, "0100000000"},
		{0x0004, "0010000000"},
		{0x0008, "0001000000"},
		{0x0010, "0000100000"},
		{0x0040, "0000010000"},
		{0x0080, "0000001000"},
		{0x0100, "0000000100"},
		{0x0200, "0000000010"},
		{0x0400, "0000000001"},
		{0xf820, "0000000000"},
		{0xffff, "1111111111"},
	}
	f, err := os.CreateTemp("", "golean-review-ir-flags-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	var input strings.Builder
	for _, r := range rows {
		fmt.Fprintf(w, "%d %s\n", r.flags, r.want)
		fmt.Fprintln(&input, r.flags)
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_REVIEW_IR_FLAGS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanReviewIRFlags", "difftest/cmd/compile/internal/ir/func-flags/review/testdata/flags_test.go"))
	var counts [10]int
	for i, got := range check.LeanRows("godiff-compiler-ir-func-flags", len(rows), strings.NewReader(input.String())) {
		want := rows[i].want
		if len(got) != len(want) {
			log.Fatalf("word %#x got %d outputs", rows[i].flags, len(got))
		}
		for j := range got {
			if got[j] != want[j] {
				counts[j]++
				fmt.Printf("word %#x output %d: got %c, want %c\n", i, j+1, got[j], want[j])
			}
		}
	}
	fmt.Printf("%d literal IR flag fixtures, mismatches %v\n", len(rows), counts)
	if counts != [10]int{} {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
