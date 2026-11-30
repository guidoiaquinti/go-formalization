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
	Mode, A, B int
	Keys       []int
	Want       string
}

func lists(count, maxLen int) [][]int {
	rows := [][]int{nil}
	level := rows
	for range maxLen {
		var next [][]int
		for _, prefix := range level {
			for i := range count {
				key := append(append([]int(nil), prefix...), i)
				next = append(next, key)
			}
		}
		rows = append(rows, next...)
		level = next
	}
	return rows
}

func main() {
	rows := []fixture{{Mode: 1}, {Mode: 2}}
	for _, a := range []int{-1, 0, 7} {
		for _, b := range []int{-1, 0, 7} {
			for _, ids := range lists(3, 3) {
				rows = append(rows, fixture{Mode: 0, A: a, B: b, Keys: ids})
			}
		}
	}
	for _, keys := range lists(7, 3) {
		rows = append(rows, fixture{Mode: 1, A: 1, Keys: keys})
	}
	for _, keys := range lists(8, 3) {
		rows = append(rows, fixture{Mode: 2, A: 1, Keys: keys})
	}
	for id := range 7 {
		rows = append(rows, fixture{Mode: 3, A: id})
	}
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprint(&input, r.Mode, " ", r.A)
		if r.Mode == 0 {
			fmt.Fprint(&input, " ", r.B)
		}
		for _, key := range r.Keys {
			fmt.Fprint(&input, " ", key)
		}
		fmt.Fprintln(&input)
	}
	f, err := os.CreateTemp("", "golean-types-bind-and-list-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	for i, got := range check.LeanRows("godiff-go-types-bind-and-list", len(rows), &input) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TYPES_BIND_AND_LIST", f.Name()))
	must(os.Unsetenv("GOLEAN_TYPES_BIND_AND_LIST_COUNT"))
	must(check.TestInPackage("go/types", "TestGoLeanTypesBindAndList", "difftest/go/types/bind-and-list/testdata/lists_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
