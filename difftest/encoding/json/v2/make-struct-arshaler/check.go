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
	Dense, Fallback bool
	Mask, Custom    int
	Expected        string
}

func expected(row fixture) string {
	zero, legacy, allow := row.Mask&1 != 0, row.Mask&2 != 0, row.Mask&4 != 0
	var members []string
	keepN := row.Dense || (!zero && !legacy)
	if row.Dense {
		members = append(members, `"n":3`, `"z":4`)
	} else if keepN {
		members = append(members, `"n":0`)
	}
	if row.Dense && (row.Custom != 1 || legacy) {
		members = append(members, `"text":`+[]string{`"abc"`, "null", `"x"`}[row.Custom])
	} else if !row.Dense && !legacy && !zero && row.Custom == 2 {
		members = append(members, `"text":"x"`)
	}
	if row.Fallback {
		if keepN && !allow {
			return "{" + strings.Join(members, ",") + "|duplicate"
		}
		members = append(members, `"n":9`, `"x":2`)
	}
	return "{" + strings.Join(members, ",") + "}|ok"
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for dense := range 2 {
		for mask := range 8 {
			for custom := range 3 {
				for fallback := range 2 {
					row := fixture{Dense: dense == 1, Fallback: fallback == 1, Mask: mask, Custom: custom}
					row.Expected = expected(row)
					rows = append(rows, row)
					fmt.Fprintln(&wire, dense, mask&1, mask>>1&1, mask>>2&1, custom, fallback)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-struct-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-struct-arshaler-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_MAKE_STRUCT_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeStructArshaler", "difftest/encoding/json/v2/make-struct-arshaler/testdata/struct_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
