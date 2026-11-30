package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode       int
	Keys, Args []int
	Want       string
}

func main() {
	rows := []struct {
		fixture
		alternative string
	}{
		{fixture{2, nil, nil, "true:0:4:1:2"}, "false:0:4:1:2"},
		{fixture{0, nil, []int{3}, "panic"}, "true:0:4:1:2"},
		{fixture{0, []int{1}, []int{0}, "false:1:4:1:2"}, "true:0:4:1:2"},
		{fixture{0, []int{1, 1}, []int{3, 0}, "false:1:4:1:2"}, "false:1:4:3:2"},
		{fixture{0, []int{1, 2}, []int{3, 5}, "false:2:4:3:5"}, "false:1:4:5:5"},
		{fixture{0, []int{4}, []int{3}, "false:1:3:1:2"}, "true:0:4:1:2"},
		{fixture{0, []int{1}, []int{4}, "false:1:4:4:2"}, "false:1:4:1:2"},
		{fixture{1, []int{1, 1}, []int{2, 4}, "false:1:4:4:2"}, "false:1:4:2:2"},
		{fixture{1, []int{4, 2}, []int{1}, "panic"}, "false:1:1:1:2"},
		{fixture{1, []int{4, 2}, []int{2, 1}, "false:2:2:1:1"}, "false:2:1:1:2"},
	}
	f, err := os.CreateTemp("", "golean-subst-map-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprint(&input, row.Mode, " ", len(row.Keys))
		for _, values := range [][]int{row.Keys, row.Args} {
			for _, v := range values {
				fmt.Fprint(&input, " ", v)
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_SUBST_MAP", f.Name()))
	const base = "difftest/go/types/subst-map/"
	must(check.TestInPackage("go/types", "TestGoLeanSubstMapIndependent", base+"testdata/subst_test.go", base+"review/testdata/identity_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-subst-map", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].alternative {
			log.Fatalf("row %d: received %q, expected %q, alternative %q", i, got, rows[i].Want, rows[i].alternative)
		}
	}
	log.Printf("%d literal native and Lean rows rejected %d alternatives, with direct nil-entry identity checks", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
