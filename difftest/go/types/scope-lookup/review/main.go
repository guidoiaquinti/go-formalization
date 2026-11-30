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
	Mode, A, B, C, D int
	Want             string
}

func main() {
	rows := []struct {
		fixture
		reject string
	}{
		{fixture{D: 1, Want: "true|true|1|0|0"}, "true|false|1|0|0"},
		{fixture{A: 2, B: 1, C: 1, Want: "true|true|0|1|0"}, "false|true|2|1|1"},
		{fixture{Mode: 1, B: 1, C: 2, Want: "true|true|2|2|0"}, "false|true|0|2|0"},
		{fixture{Mode: 1, A: 2, B: 1, C: 1, Want: "false|true|2|1|0"}, "true|true|2|1|1"},
		{fixture{Mode: 2, Want: "obj|obj|1|1"}, "obj|obj|0|2"},
		{fixture{Mode: 2, B: 2, Want: "obj|obj|2|1"}, "obj|obj|1|1"},
		{fixture{Mode: 2, A: 1, Want: "recursive|nil|0|1"}, "recursive|recursive|0|2"},
		{fixture{Mode: 2, A: 2, Want: "name|nil|0|1"}, "obj|obj|1|1"},
		{fixture{Mode: 2, A: 3, Want: "nil-callback|nil|0|1"}, "nil|nil|0|1"},
		{fixture{Mode: 2, A: 4, Want: "callback|nil|0|1"}, "callback|callback|0|2"},
		{fixture{Mode: 3, A: 10, B: 5, C: 0, D: 5, Want: "2:2"}, "3:3"},
		{fixture{Mode: 3, A: 10, B: 5, C: 0, Want: "1:1"}, "3:3"},
		{fixture{Mode: 3, A: 10, B: 5, C: -1, D: 4, Want: "0:0"}, "2:2"},
		{fixture{Mode: 4, A: 1, Want: "obj|0"}, "name|1"},
	}
	f, err := os.CreateTemp("", "golean-types-scope-lookup-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	var input bytes.Buffer
	enc := gob.NewEncoder(f)
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprint(&input, row.Mode, " ", row.A, " ", row.B)
		if row.Mode != 2 {
			fmt.Fprint(&input, " ", row.C, " ", row.D)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TYPES_SCOPE_LOOKUP", f.Name()))
	must(os.Setenv("GOLEAN_TYPES_SCOPE_LOOKUP_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanScopeLookup", "difftest/go/types/scope-lookup/testdata/scope_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-scope-lookup", len(rows), &input) {
		row := rows[i]
		if got != row.Want || got == row.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, row.Want, row.reject)
		}
	}
	fmt.Printf("%d literal scope lookup controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
