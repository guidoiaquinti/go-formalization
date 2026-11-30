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
	Tilde, TypeID, Index, Stop int
	IDs                        []int
	Want                       string
}

func main() {
	cases := []fixture{
		{1, 0, 0, 0, nil, "true,0|true|0|𝓤:∅|panic"},
		{1, 3, 2, 1, []int{3, 0, 3}, "true,3|true|3|~*int:∅|shared|3|3|3,0|1|~string | int | ~string"},
		{0, 2, -1, 8, []int{0, 6}, "false,2|false|2|string:∅|shared|2|panic|0,6|1|int | bool"},
		{0, 1, 2, 0, []int{0, 1}, "false,1|false|1|int:∅|shared|2|panic|0|1|int | ~int"},
	}
	file, err := os.CreateTemp("", "types-union-terms-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.Tilde, " ", c.TypeID, " ", c.Index, " ", c.Stop)
		for _, id := range c.IDs {
			fmt.Fprint(&input, " ", id)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_UNION_TERMS", file.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanUnionTerms", "difftest/go/types/union-terms/testdata/terms_test.go"))
	must(check.TestInPackage("go/types", "TestGoLeanUnionTermIdentityControl", "difftest/go/types/union-terms/review/testdata/identity_test.go"))
	rows := check.LeanRows("godiff-go-types-union-terms", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q, want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "false,0"}, {1, 1, "false"}, {1, 2, "1"}, {0, 3, "~𝓤:∅"}, {1, 3, "~*int:𝓤"},
		{0, 4, "shared"}, {1, 4, "copied"}, {1, 5, "2"}, {1, 6, "0"}, {2, 6, "0"}, {3, 6, "1"},
		{1, 7, "3,0,3"}, {3, 7, "0,1"}, {1, 8, "0"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	if strings.Join(strings.Split(rows[1], "|")[9:], "|") == "~string | int" {
		log.Fatal("format discarded a repeated term")
	}
	fmt.Println("Four literal Go and Lean fixtures reject fifteen incorrect observations. Native controls cover exact identity and restart.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
