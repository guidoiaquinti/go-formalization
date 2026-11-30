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
	Top, Comparable, Methods, Stop int
	Codes                          []int
	Want                           string
}

func main() {
	cases := []fixture{
		{0, 0, 0, 4, nil, "true|false|false|false|true:0|true:0/0|true:0|true:0/0"},
		{1, 1, 0, 4, nil, "false|false|false|false|true:0|true:0/0|true:0|true:0/0"},
		{1, 0, 1, 0, nil, "false|true|false|false|false:0|false:0/0|false:0|false:0/0"},
		{1, 0, 0, 4, nil, "false|true|true|false|true:0|true:0/0|true:0|true:0/0"},
		{0, 0, 0, 1, []int{7, 3, 2}, "false|false|false|true|false:1,2|false:4/2,4/1|false:1,2|false:4/2,4/1"},
	}
	mutants := []struct {
		symbol         string
		fixture, field int
		altered        string
	}{
		{"_TypeSet.IsEmpty", 0, 0, "false"},
		{"_TypeSet.IsMethodSet", 1, 1, "true"},
		{"_TypeSet.IsAll", 2, 2, "true"},
		{"_TypeSet.hasTerms", 3, 3, "true"},
		{"_TypeSet.is", 2, 4, "true:"},
		{"_TypeSet.is", 4, 4, "false:1,2,3"},
		{"_TypeSet.all", 4, 5, "false:4/1,4/1"},
		{"TypeParam.is", 4, 6, "true:1,2"},
		{"TypeParam.typeset", 4, 7, "false:2/2,4/1"},
	}
	file, err := os.CreateTemp("", "go-lean-type-set-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.Top, " ", c.Comparable, " ", c.Methods, " ", c.Stop)
		for _, code := range c.Codes {
			fmt.Fprint(&input, " ", code)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(file.Close())
	rows := check.LeanRows("godiff-go-types-type-set-views", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: Lean %q, want %q", i, got, cases[i].Want)
		}
	}
	must(os.Setenv("GOLEAN_TYPE_SET_VIEWS", file.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanTypeSetViews", "difftest/go/types/type-set-views/testdata/typeset_test.go"))
	for _, m := range mutants {
		parts := strings.Split(rows[m.fixture], "|")
		parts[m.field] = m.altered
		if strings.Join(parts, "|") == cases[m.fixture].Want {
			log.Fatalf("altered observation survived: %s", m.symbol)
		}
	}
	fmt.Printf("passed %d direct fixtures and rejected %d altered observations\n", len(cases), len(mutants))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
