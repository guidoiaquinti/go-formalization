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
		{fixture{A: 1, B: 2, C: 1, D: 2, Want: "1:3:5:7:3:true:trace"}, "1:2:5:7:2:true:trace"},
		{fixture{A: 2, C: 1, D: 1, Want: "2:0:3:4:0:true:trace"}, "2:1:3:4:1:true:trace"},
		{fixture{D: 1, Want: "0:0:3:4:0:false:trace"}, "0:0:3:4:0:true:trace"},
		{fixture{A: 1, B: 1, C: 1, Want: "panic"}, "1:2:0:0:2:true:trace"},
		{fixture{Mode: 1, A: -1, Want: "panic"}, "0"},
		{fixture{Mode: 1, A: 0, Want: "0"}, "panic"},
		{fixture{Mode: 1, A: 2, Want: "2"}, "0"},
		{fixture{Mode: 2, A: 1, B: 1, C: 1, Want: "2"}, "1"},
		{fixture{Mode: 2, A: 1, B: 1, Want: "1"}, "2"},
		{fixture{Mode: 2, A: 1, Want: "panic"}, "1"},
		{fixture{Mode: 3, A: 10, B: 5, C: 0, D: 5, Want: "2:2:2"}, "3:3:3"},
		{fixture{Mode: 3, A: 10, B: 5, C: 0, Want: "1:1:1"}, "2:2:0"},
		{fixture{Mode: 3, A: 10, B: 5, C: -1, D: 4, Want: "0:0:0"}, "2:2:2"},
	}
	f, err := os.CreateTemp("", "golean-checker-scopes-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	var input bytes.Buffer
	enc := gob.NewEncoder(f)
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprint(&input, row.Mode, " ", row.A)
		switch row.Mode {
		case 0, 3:
			fmt.Fprint(&input, " ", row.B, " ", row.C, " ", row.D)
		case 2:
			fmt.Fprint(&input, " ", row.B, " ", row.C)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_CHECKER_SCOPES", f.Name()))
	must(os.Setenv("GOLEAN_CHECKER_SCOPES_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanCheckerScopes", "difftest/go/types/checker-scopes/testdata/scopes_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-checker-scopes", len(rows), &input) {
		row := rows[i]
		if got != row.Want || got == row.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, row.Want, row.reject)
		}
	}
	fmt.Printf("%d literal checker scope controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
