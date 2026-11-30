package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, A, B int
	Keys       []int
	Want       string
}

func main() {
	rows := []struct {
		fixture
		reject string
	}{
		{fixture{A: -1, B: 7, Want: "nil-list:-1,7"}, "list:-1,7"},
		{fixture{A: -1, B: -1, Keys: []int{1, 0}, Want: "list:1,0"}, "list:0,1"},
		{fixture{A: -1, B: -1, Keys: []int{0, 0, 1}, Want: "rebind:0,-1"}, "rebind:-1,-1"},
		{fixture{A: -1, B: -1, Keys: []int{1, 2, 0}, Want: "nil-parameter:-1,0"}, "nil-parameter:-1,-1"},
		{fixture{Mode: 1, Want: "panic"}, "[]"},
		{fixture{Mode: 1, A: 1, Keys: []int{3, 4, 5}, Want: "[T, É, int/* type parameter */]"}, "[T,É,int]"},
		{fixture{Mode: 1, A: 1, Keys: []int{2, 0}, Want: "panic"}, "[T, <nil>]"},
		{fixture{Mode: 2, A: 1, Keys: []int{0, 3, 5}, Want: "[<nil>, named.X, int/* type parameter */]"}, "[<nil>, X, int]"},
		{fixture{Mode: 2, A: 1, Keys: []int{6}, Want: "panic"}, "[<nil>]"},
		{fixture{Mode: 3, A: 0, Want: "panic"}, "<unnamed type parameter>"},
		{fixture{Mode: 3, A: 1, Want: "<unnamed type parameter>"}, ""},
		{fixture{Mode: 3, A: 6, Want: "any/* type parameter */"}, "any"},
	}
	f, err := os.CreateTemp("", "golean-types-bind-list-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	var input bytes.Buffer
	enc := gob.NewEncoder(f)
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		fmt.Fprint(&input, r.Mode, " ", r.A)
		if r.Mode == 0 {
			fmt.Fprint(&input, " ", r.B)
		}
		for _, id := range r.Keys {
			fmt.Fprint(&input, " ", id)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TYPES_BIND_AND_LIST", f.Name()))
	must(os.Setenv("GOLEAN_TYPES_BIND_AND_LIST_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanTypesBindAndList", "difftest/go/types/bind-and-list/testdata/lists_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-bind-and-list", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal bind/list controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
