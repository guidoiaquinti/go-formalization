package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Object, Kind, Selected int
	Args                   []int
	Want                   string
}

func main() {
	cases := []fixture{
		{1, 1, 0, nil, "1:1:1:1:-:-||-"},
		{2, 2, 0, nil, "2:2:2:1:-:-||-"},
		{3, 3, 0, nil, "3:3:3:1:-:-||-"},
		{2, 4, 0, []int{3}, "2:2:4:4:1:-|0|2:2:5:5:1:3:3"},
		{3, 4, 1, []int{2, 3, 1}, "3:3:4:4:1,2,3:-|0,1,2|3:3:5:5:1,2,3:2,3,1:3"},
		{1, 4, 3, []int{1, 2, 1, 3}, "1:1:4:4:1,2,3,4:-|0,1,2,3|1:1:5:5:1,2,3,4:1,2,1,3:3"},
	}
	f, err := os.CreateTemp("", "alias-metadata-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprint(&input, c.Object, " ", c.Kind, " ", c.Selected)
		for _, a := range c.Args {
			fmt.Fprint(&input, " ", a)
		}
		input.WriteByte('\n')
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ALIAS_METADATA", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanAliasMetadata", "difftest/go/types/alias-meta/testdata/alias_test.go"))
	rows := check.LeanRows("godiff-go-types-alias-metadata", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, section, field int
		wrong               string
	}{
		{0, 0, 4, ""}, {1, 0, 3, "2"}, {2, 0, 2, "1"}, {2, 0, 3, "3"},
		{3, 2, 0, "202"}, {3, 2, 1, "102"}, {3, 2, 2, "4"},
		{4, 2, 5, "1,3,2"}, {4, 2, 6, "2"}, {5, 2, 4, "4,3,2,1"},
		{5, 1, 0, "1,2,3,4"},
	} {
		if strings.Split(strings.Split(rows[m.row], "|")[m.section], ":")[m.field] == m.wrong {
			log.Fatalf("row %d rejected identity or order check", m.row)
		}
	}
	fmt.Println("Six pinned Go and Lean alias fixtures reject eleven incorrect observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
