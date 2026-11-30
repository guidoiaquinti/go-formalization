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
	Mode, Checker, Obj, Linked, RHS, Methods int
	Want                                     string
}

func main() {
	rows := []struct {
		fixture
		alternative string
	}{
		{fixture{0, 0, 1, 0, 0, 0, "1|10|0|nil|false|true|0|false|false"}, "1|10|0|nil|false|false|0|false|false"},
		{fixture{0, 0, 2, 1, 1, 1, "2|9|1|[]|false|false|1|true|true"}, "2|10|1|[]|false|false|1|true|true"},
		{fixture{0, 0, 1, 1, 3, 2, "panic"}, "1|9|3|[1,2,1]|false|false|3|true|true"},
		{fixture{0, 0, 2, 0, 4, 0, "panic"}, "2|10|4|nil|false|false|4|true|true"},
		{fixture{0, 0, 2, 0, 5, 2, "2|10|5|[1,2,1]|false|false|5|true|true"}, "2|10|1|[1,2,1]|false|false|1|true|true"},
		{fixture{0, 0, 1, 0, 6, 0, "1|10|6|nil|false|false|6|true|true"}, "1|10|0|nil|false|true|0|false|false"},
		{fixture{0, 0, 1, 0, 7, 1, "1|10|7|[]|false|false|7|true|true"}, "1|10|7|nil|false|false|7|true|true"},
		{fixture{1, 1, 2, 1, 4, 2, "2|9|4|[1,2,1]|true|false|0|false|false"}, "panic"},
		{fixture{1, 0, 1, 0, 0, 1, "1|10|0|[]|false|false|0|false|false"}, "1|10|0|[]|true|true|0|false|false"},
		{fixture{1, 1, 0, 0, 2, 2, "panic"}, "0|10|2|[1,2,1]|true|false|0|false|false"},
	}
	f, err := os.CreateTemp("", "golean-new-named-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprintln(&input, row.Mode, row.Checker, row.Obj, row.Linked, row.RHS, row.Methods)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NEW_NAMED", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanNewNamed",
		"difftest/go/types/new-named/testdata/named_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-new-named", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].alternative {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, rows[i].Want, rows[i].alternative)
		}
	}
	log.Printf("%d native and Lean literal cases rejected %d alternatives", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
