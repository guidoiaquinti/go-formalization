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
	Obj, Initial, Replacement, Index, Linked int
	Want                                     string
}

func main() {
	cases := []fixture{
		{1, 0, 0, -1, 0, "1|-1|0|1|-1|panic|true|0|panic|0"},
		{2, 5, 0, 3, 1, "2|-1|7|99|3|7|true|7|7|5"},
		{3, 3, 6, 1, 0, "3|-1|3|3|1|2|false|7|7|6"},
		{1, 2, 4, 2, 1, "1|-1|2|99|2|2|false|4|0|0"},
		{2, 1, 3, 0, 0, "2|-1|1|2|0|0|false|3|2|0"},
		{3, 6, 5, -1, 1, "3|-1|7|99|-1|7|false|7|7|5"},
	}
	file, err := os.CreateTemp("", "golean-typeparam-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, c.Obj, c.Initial, c.Replacement, c.Index, c.Linked)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_TYPEPARAM_STATE", file.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanTypeParamState",
		"difftest/go/types/typeparam-state/testdata/typeparam_test.go"))
	rows := check.LeanRows("godiff-go-types-typeparam-state", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	mutations := []struct {
		row, field int
		value      string
	}{
		{1, 0, "99"}, {1, 1, "0"}, {1, 2, "5"}, {1, 3, "2"},
		{1, 4, "-1"}, {1, 6, "false"}, {1, 7, "0"},
		{2, 5, "3"}, {2, 9, "0"}, {3, 8, "panic"},
	}
	for _, mutation := range mutations {
		if strings.Split(rows[mutation.row], "|")[mutation.field] == mutation.value {
			log.Fatalf("row %d field %d did not reject %q", mutation.row, mutation.field, mutation.value)
		}
	}
	fmt.Println("Six fixed Go and Lean type parameter receipts distinguished ten altered observations.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
