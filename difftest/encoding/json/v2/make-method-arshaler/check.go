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
	Kind, Input    int
	Legacy, Forced bool
	Expected       string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for kind := range 5 {
		for legacy := range 2 {
			for forced := range 2 {
				for input, stream := range []string{`"stream"`, `"json"`, "mutation", "singular"} {
					output := `false|"default"`
					switch kind {
					case 0:
						if legacy == 1 && forced == 1 {
							stream = `"json"`
						}
						output = "true|" + stream
					case 1:
						output = `true|"append"`
						if legacy == 1 && forced == 1 {
							output = `true|"text"`
						}
					}
					rows = append(rows, fixture{kind, input, legacy == 1, forced == 1, output})
					fmt.Fprintln(&wire, kind, legacy, forced, input)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-method-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-method-arshaler-*")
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
	if err := os.Setenv("GOLEAN_MAKE_METHOD_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeMethodArshaler", "difftest/encoding/json/v2/make-method-arshaler/testdata/method_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
