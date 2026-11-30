package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type profile struct {
	Nil   bool
	Cap   int
	Items []int
}

type fixture struct {
	Inputs [3]profile
	Want   string
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	const bridge = "godiff-compiler-method-fields"
	rows := []fixture{
		{[3]profile{{Cap: 3, Items: []int{1}}, {Cap: 2, Items: []int{1}}, {Cap: 4, Items: []int{1}}},
			"1:3:1/3:4:1/1:3:1/2:2:1/3:4:1/2:2:1/1:3:1/3:4:1"},
		{[3]profile{{Cap: 3, Items: []int{2, 0, 2}}, {Cap: 1, Items: []int{0}}, {Cap: 5}},
			"1:3:2,0,2/nil/1:3:2,0,2/2:1:0/nil/2:1:0/1:3:2,0,2/nil"},
		{[3]profile{{Nil: true}, {Cap: 4, Items: []int{2}}, {Cap: 2, Items: []int{0, 0}}},
			"nil/3:2:0,0/nil/2:4:2/3:2:0,0/2:4:2/nil/3:2:0,0"},
		{[3]profile{{Cap: 4, Items: []int{2, 1}}, {Cap: 3}, {Nil: true}},
			"1:4:2,1/nil/1:4:2,1/nil/nil/nil/1:4:2,1/nil"},
	}
	f, err := os.CreateTemp("", "golean-method-fields-review-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range rows {
		must(encoder.Encode(c))
		for _, p := range c.Inputs {
			fmt.Fprint(&input, p.Cap, " ", len(p.Items), " ")
			for _, token := range p.Items {
				fmt.Fprint(&input, token, " ")
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	rejected := 0
	for i, got := range check.LeanRows(bridge, len(rows), strings.NewReader(input.String())) {
		if got != rows[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, rows[i].Want)
		}
		for _, m := range []struct {
			row, column int
			alternative string
		}{
			{0, 0, "0:1:1"}, // copy fields.Slice
			{1, 1, "3:5:"},  // keep present-empty fields.Set
			{0, 2, "2:2:1"}, // use all-methods for Methods
			{0, 3, "1:3:1"}, // use direct methods for AllMethods
			{0, 4, "1:3:1"}, // retain the old direct list
			{0, 5, "3:4:1"}, // also update the all-method list
			{0, 6, "3:4:1"}, // also update the direct list
			{0, 7, "2:2:1"}, // retain the old all-method list
		} {
			if i == m.row && strings.Split(got, "/")[m.column] != m.alternative {
				rejected++
			}
		}
	}
	must(os.Setenv("GOLEAN_COMPILER_METHOD_FIELDS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanMethodFields",
		"difftest/cmd/compile/internal/types/method-fields/testdata/fields_test.go"))
	if rejected != 8 {
		log.Fatalf("rejected %d altered outputs, want 8", rejected)
	}
	fmt.Printf("%d independent literal method-list fixtures passed and rejected %d altered outputs\n", len(rows), rejected)
}
