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
	Input, Expected string
	Mode            int
}

func main() {
	var fixtures []fixture
	var wire bytes.Buffer
	for _, leading := range []string{" ", "\t", "\r\n"} {
		for _, token := range []string{"true", "false", "null", "[true, null]", "[true,]"} {
			input := leading + token
			step := fmt.Sprintf("%s@%d", token, len(input))
			if token == "[true,]" {
				step = "syntax@0"
			}
			success := step + " cold"
			for mode, expected := range []string{success, success, "io@0 cold " + step} {
				fixtures = append(fixtures, fixture{input, expected, mode})
				fmt.Fprint(&wire, mode)
				for _, b := range []byte(input) {
					fmt.Fprintf(&wire, " %d", b)
				}
				fmt.Fprintln(&wire)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-decoder-state-read-value", len(fixtures), &wire) {
		if r := fixtures[i]; got != r.Expected {
			log.Fatalf("fixture %+v: Lean %q", r, got)
		}
	}
	f, err := os.CreateTemp("", "golean-decoder-state-value-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(fixtures)
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	if encodeErr != nil {
		log.Fatal(encodeErr)
	}
	if err := os.Setenv("GOLEAN_DECODER_STATE_VALUE", f.Name()); err != nil {
		log.Fatal(err)
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanDecoderStateValue",
		"difftest/encoding/json/jsontext/decoder-state-read-value/testdata/read_value_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d decoderState.ReadValue cases passed\n", len(fixtures))
}
