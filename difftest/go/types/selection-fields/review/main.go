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
	Present, Indirect, HasIndex bool
	Kind, Recv, Obj             int
	Path                        []int
	Want                        string
}

func main() {
	cases := []fixture{
		{Want: "panic|panic|panic|panic|panic"},
		{Present: true, Kind: -31, Recv: 2, Obj: 1, Indirect: false, HasIndex: true,
			Path: []int{3, -1, 3}, Want: "-31|2|1|[3,-1,3]|false"},
		{Present: true, Kind: 1, Recv: 0, Obj: 2, Indirect: true, HasIndex: true,
			Want: "1|0|2|[]|true"},
		{Present: true, Kind: 2, Recv: 1, Obj: 0, Indirect: false,
			Want: "2|1|0|nil|false"},
	}
	var input bytes.Buffer
	f, err := os.CreateTemp("", "golean-selection-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	for _, c := range cases {
		if !c.Present {
			fmt.Fprintln(&input, 0)
		} else {
			fmt.Fprint(&input, 1, " ", c.Kind, " ", c.Recv, " ", c.Obj, " ", bit(c.Indirect), " ", bit(c.HasIndex))
			for _, index := range c.Path {
				fmt.Fprint(&input, " ", index)
			}
			fmt.Fprintln(&input)
		}
		must(enc.Encode(c))
	}
	must(f.Close())
	rows := check.LeanRows("godiff-go-types-selection-fields", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: Lean got %q, want %q", i, got, cases[i].Want)
		}
	}
	mutants := []struct {
		row, field int
		wrong      string
	}{
		{1, 0, "0"},
		{1, 1, "1"},
		{1, 2, "0"},
		{1, 3, "[-1,3,3]"},
		{2, 3, "nil"},
		{1, 4, "true"},
		{2, 4, "false"},
	}
	for _, m := range mutants {
		if strings.Split(rows[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted altered observation %q", m.row, m.field, m.wrong)
		}
	}
	must(os.Setenv("GOLEAN_TYPES_SELECTION_FIELDS", f.Name()))
	const root = "difftest/go/types/selection-fields/"
	must(check.TestInPackage("go/types", "TestGoLeanSelectionFields", root+"testdata/selection_test.go"))
	must(check.TestInPackage("go/types", "TestGoLeanSelectionIndexAlias", root+"review/testdata/alias_test.go"))
	fmt.Printf("Selection fields: %d fixed Go and Lean rows, %d projection mutations and one copying mutant rejected\n", len(cases), len(mutants))
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
