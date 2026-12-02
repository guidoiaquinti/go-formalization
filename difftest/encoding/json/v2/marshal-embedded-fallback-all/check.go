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
	Index    int
	Check    bool
	Expected string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	tests := []string{
		"|ok", "|ok", `,"z":1,"b":2|ok`, `,"a":2|ok`, "|object",
		`,"z":1|raw`, `,"z"|raw`, "|ok", `,"b":2,"z":1|ok`, `,"a":2,"z":1|ok`,
	}
	for index, normal := range tests {
		for check := range 2 {
			expected := normal
			if check == 1 && (index == 3 || index == 9) {
				expected = "|duplicate"
			}
			rows = append(rows, fixture{index, check == 1, `{"a":0` + expected})
			fmt.Fprintln(&wire, index, check)
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-marshal-embedded-fallback-all", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-marshal-embedded-fallback-all-*")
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
	if err := os.Setenv("GOLEAN_MARSHAL_EMBEDDED_FALLBACK_ALL", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMarshalEmbeddedFallbackAll", "difftest/encoding/json/v2/marshal-embedded-fallback-all/testdata/embedded_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
