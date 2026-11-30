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
	Space, String, Safe, Fail bool
	Body, Expected            string
}

func main() {
	var fixtures []fixture
	var wire bytes.Buffer
	for _, input := range []struct {
		stringKind, safe bool
		body             string
	}{
		{true, true, "abc"},
		{true, false, "abc"},
		{true, false, "a\"b\n"},
		{true, false, ""},
		{false, false, "-12.5"},
	} {
		for space := range 2 {
			for fail := range 2 {
				expected := "[null,"
				if space == 1 {
					expected += " "
				}
				if input.stringKind {
					expected += strconv.Quote(input.body)
				} else {
					expected += input.body
				}
				if fail == 1 {
					expected = "callback"
				}
				fixtures = append(fixtures, fixture{space == 1, input.stringKind, input.safe, fail == 1, input.body, expected})
				code := func(flag bool) int {
					if flag {
						return 1
					}
					return 0
				}
				fmt.Fprint(&wire, space, " ", code(input.stringKind), " ", code(input.safe), " ", fail)
				for _, b := range []byte(input.body) {
					fmt.Fprintf(&wire, " %d", b)
				}
				fmt.Fprintln(&wire)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-encoder-append-raw", len(fixtures), &wire) {
		if r := fixtures[i]; got != r.Expected {
			log.Fatalf("fixture %+v: Lean %q", r, got)
		}
	}
	if err := runGo(fixtures); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d encoderState.AppendRaw cases passed\n", len(fixtures))
}

func runGo(fixtures []fixture) error {
	f, err := os.CreateTemp("", "golean-encoder-append-raw-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(fixtures)
	if err := f.Close(); err != nil {
		return err
	}
	if encodeErr != nil {
		return encodeErr
	}
	if err := os.Setenv("GOLEAN_ENCODER_APPEND_RAW", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanEncoderAppendRaw",
		"difftest/encoding/json/jsontext/encoder-append-raw/testdata/append_raw_test.go")
}
