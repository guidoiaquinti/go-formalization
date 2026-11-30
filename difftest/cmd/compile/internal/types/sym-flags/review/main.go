package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	literals := []struct {
		word, next int
		want       string
	}{
		{0, 1, "0:1,0:2,0:4,0:8,0:16"},
		{255, 0, "1:254,1:253,1:251,1:247,1:239"},
		{181, 0, "1:180,0:181,1:177,0:181,1:165"},
		{181, 1, "1:181,0:183,1:181,0:189,1:181"},
		{128, 1, "0:129,0:130,0:132,0:136,0:144"},
	}
	var in, native strings.Builder
	for _, c := range literals {
		fmt.Fprintln(&in, c.word, c.next)
		fmt.Fprintln(&native, c.word, c.next, c.want)
	}
	must(os.Setenv("GOLEAN_SYM_FLAGS_REVIEW", native.String()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanSymFlagLiterals",
		"difftest/cmd/compile/internal/types/sym-flags/review/testdata/flags_test.go"))
	rows := check.LeanRows("godiff-compiler-sym-flags", len(literals), strings.NewReader(in.String()))
	for i, got := range rows {
		if got != literals[i].want {
			log.Fatalf("word %#x -> %d: got %q want %q", literals[i].word, literals[i].next, got, literals[i].want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "0:2"}, {1, 1, "1:255"}, {2, 2, "0:181"},
		{3, 3, "0:181"}, {4, 4, "0:16"}, {1, 4, "1:0"},
	} {
		if strings.Split(rows[m.row], ",")[m.col] == m.wrong {
			log.Fatalf("row %d flag %d accepted incorrect observation", m.row, m.col)
		}
	}
	// The isolated high bit witnesses a getter that tests any bit and a no-op setter
	// for each flag. The first component is the read flag and the second is the new word.
	fields := strings.Split(rows[4], ",")
	for i, field := range fields {
		read, updated, _ := strings.Cut(field, ":")
		if read == "1" || updated == "128" {
			log.Fatalf("symbol flag %d accepted a nonzero-word getter or no-op setter", i)
		}
	}
	fmt.Println("Five pinned Go and Lean symbol flag fixtures reject six original and ten declaration-specific alternatives")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
