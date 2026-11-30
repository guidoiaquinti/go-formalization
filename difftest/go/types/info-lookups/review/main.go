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
	Mode, Target, Table, Def, Use int
	Want                          string
}

func main() {
	cases := []struct {
		row   fixture
		wrong string
	}{
		{fixture{0, 0, 1, 2, 3, "true|2|1"}, "false|2|1"},
		{fixture{0, 0, 1, 6, 5, "true|6|3"}, "true|5|3"},
		{fixture{0, 0, 2, 4, 8, "true|4|0"}, "true|4|panic"},
		{fixture{0, 0, 0, 4, 8, "false|4|panic"}, "false|8|2"},
		{fixture{0, 0, 0, 1, 8, "false|8|2"}, "false|0|0"},
		{fixture{0, 0, 4, 3, 2, "true|3|3"}, "true|3|2"},
		{fixture{0, 3, 0, 8, 2, "false|8|0"}, "false|8|2"},
		{fixture{0, 2, 3, 2, 8, "true|2|2"}, "true|2|0"},
		{fixture{1, 1, 0, 5, 6, "5"}, "6"},
		{fixture{1, 0, 0, 5, 6, "6"}, "5"},
		{fixture{1, 2, 0, 8, 6, "0"}, "6"},
		{fixture{1, 3, 0, 7, 5, "0"}, "5"},
	}
	file, err := os.CreateTemp("", "golean-info-lookups-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		must(enc.Encode(c.row))
		if c.row.Mode == 0 {
			fmt.Fprintln(&input, 0, c.row.Target, c.row.Table, c.row.Def, c.row.Use)
		} else {
			fmt.Fprintln(&input, 1, c.row.Target, c.row.Def, c.row.Use)
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_INFO_LOOKUPS", file.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanInfoLookups",
		"difftest/go/types/info-lookups/testdata/info_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-info-lookups", len(cases), &input) {
		c := cases[i]
		if got != c.row.Want || got == c.wrong {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, c.row.Want, c.wrong)
		}
	}
	log.Printf("%d independent native Go and Lean rows rejected %d altered lookup outcomes", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
