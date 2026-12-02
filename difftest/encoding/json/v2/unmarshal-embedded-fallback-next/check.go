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
	Kind, State     int
	Input, Expected string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	add := func(kind, state, input int, token, want string) {
		rows = append(rows, fixture{kind, state, token, want})
		fmt.Fprintln(&wire, kind, state, input)
	}
	for state, prefix := range []string{"{", "{", "{", `{"z":7,`, "[]", `{"z":7,`} {
		if state == 4 {
			add(0, state, 0, "1", "[]|object")
			add(0, state, 1, "!", "[]|object")
		} else {
			add(0, state, 0, "1", prefix+`"\u0061":1}|ok`)
			add(0, state, 1, "!", prefix+`"\u0061":|syntax`)
		}
	}
	for state, rest := range []string{"", ",z:8", ",z:8"} {
		old := 0
		if state == 2 {
			old = 7
		}
		add(1, state, 0, "1", "{a:1"+rest+"}|ok")
		add(1, state, 1, "true", fmt.Sprintf("{a:%d%s}|type", old, rest))
		add(1, state, 2, "null", "{a:0"+rest+"}|ok")
	}
	for i, got := range check.LeanRows("godiff-json-v2-unmarshal-embedded-fallback-next", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-unmarshal-embedded-fallback-next-*")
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
	if err := os.Setenv("GOLEAN_UNMARSHAL_EMBEDDED_FALLBACK_NEXT", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanUnmarshalEmbeddedFallbackNext", "difftest/encoding/json/v2/unmarshal-embedded-fallback-next/testdata/embedded_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
