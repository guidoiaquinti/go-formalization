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

func main() {
	cases := []struct {
		Mode, Index, Stop int
		IDs               []int
		Want              string
	}{
		{0, 0, 0, nil, "nil|0|panic||nil|0|panic||nil"},
		{1, 0, 1, nil, "nil|0|panic||nil|0|panic||nil"},
		{2, -1, 0, nil, "[]|0|panic||[]|0|panic||nil"},
		{2, 0, 0, []int{0, 7, 2}, "[0,7,2]|3|0|0|[0,7,2]|3|0|0|shared"},
		{2, 1, 1, []int{3, 1, 4, 1}, "[3,1,4,1]|4|1|3,1|[3,1,4,1]|4|1|3,1|shared"},
	}
	f, err := os.CreateTemp("", "go-types-list-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.Mode, " ", c.Index, " ", c.Stop)
		for _, id := range c.IDs {
			fmt.Fprint(&input, " ", id)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TYPE_LISTS", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanTypeLists", "difftest/go/types/type-lists/testdata/lists_test.go"))
	rows := check.LeanRows("godiff-go-types-type-lists", len(cases), &input)
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d: got %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, column int
		wrong       string
	}{
		{2, 0, "nil"}, {3, 1, "2"}, {3, 2, "panic"}, {3, 3, "0,7,2"}, {2, 4, "nil"},
		{4, 5, "3"}, {4, 6, "3"}, {4, 7, "3,1,4,1"}, {4, 8, "copied"},
	} {
		if strings.Split(rows[m.row], "|")[m.column] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.column)
		}
	}
	fmt.Println("Five independent native and Lean fixtures reject nine wrong results.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
