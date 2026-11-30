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
	Object, Kind, Methods, Selected int
	Args                            []int
	Want                            string
}

func main() {
	cases := []fixture{
		{1, 1, 0, 0, nil, "0|1:1:1:1:-:-:0||-"},
		{2, 2, 1, 0, nil, "0|2:2:2:2:-:-:1||-"},
		{2, 3, 2, 0, nil, "0|2:2:3:3:-:-:2||-"},
		{1, 4, 2, 0, []int{2}, "0|1:1:4:4:1:-:2|0|1:1:5:5:1:2:2:2"},
		{2, 4, 0, 1, []int{1, 2, 1}, "0|2:2:4:4:1,2,3:-:0|0,1,2|2:2:5:5:1,2,3:1,2,1:0:2"},
		{1, 4, 1, 2, []int{2, 1, 1}, "0|1:1:4:4:1,2,3:-:1|0,1,2|1:1:5:5:1,2,3:2,1,1:1:1"},
	}
	f, err := os.CreateTemp("", "named-meta-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprint(&input, c.Object, " ", c.Kind, " ", c.Methods, " ", c.Selected)
		for _, a := range c.Args {
			fmt.Fprint(&input, " ", a)
		}
		input.WriteByte('\n')
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAMED_METADATA", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanNamedMetadata", "difftest/go/types/named-meta/testdata/named_test.go"))
	rows := check.LeanRows("godiff-go-types-named-metadata", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, section, field int
		wrong               string
	}{
		{0, 0, 0, "-1"}, {0, 1, 4, ""}, {1, 1, 2, "1"}, {2, 1, 3, "0"}, {2, 1, 6, "1"},
		{3, 3, 0, "101"}, {3, 3, 1, "101"}, {3, 3, 6, "0"},
		{0, 1, 2, "0"}, {0, 1, 3, "0"}, // SetUnderlying leaves the new declaration unresolved
		{4, 3, 5, "1,1,2"}, {4, 3, 7, "1"}, {5, 2, 0, "1,2,3"},
	} {
		if strings.Split(strings.Split(rows[m.row], "|")[m.section], ":")[m.field] == m.wrong {
			log.Fatalf("row %d accepted incorrect named metadata", m.row)
		}
	}
	fmt.Println("Six pinned Go and Lean named metadata fixtures reject thirteen incorrect observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
