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
	Cap, Base, Start, End, Mode int
	Input, Expected             string
}

func main() {
	var fixtures []fixture
	var wire bytes.Buffer
	for _, initial := range []struct {
		cap, start, end int
		input           string
		low, high       int
	}{
		{0, 0, 0, "", 64, 64},
		{8, 0, 0, "", 8, 16},
		{8, 0, 3, "abcde", 8, 16},
		{8, 0, 3, "abcdef", 16, 16},
		{8, 2, 4, "abcdef", 8, 16},
	} {
		for profile, base := range []int{0, 30} {
			cap := []int{initial.low, initial.high}[profile]
			for mode, status := range []string{"ok", "unexpected-eof", "pipe"} {
				output := initial.input[initial.start:]
				if mode == 0 {
					output += "z"
				}
				expected := strings.TrimSpace(fmt.Sprintf("%s %d %d %d %s",
					status, cap, base+initial.start, initial.end-initial.start, output))
				fixtures = append(fixtures, fixture{initial.cap, base, initial.start, initial.end,
					mode, initial.input, expected})
				fmt.Fprintln(&wire, initial.cap, len(initial.input), base, initial.start, initial.end, mode)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-decoder-fetch", len(fixtures), &wire) {
		if r := fixtures[i]; got != r.Expected {
			log.Fatalf("fixture %+v: Lean %q", r, got)
		}
	}
	if err := runGo(fixtures); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d decoderState.fetch cases passed\n", len(fixtures))
}

func runGo(fixtures []fixture) error {
	f, err := os.CreateTemp("", "golean-decoder-fetch-*")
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
	if err := os.Setenv("GOLEAN_DECODER_FETCH", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanDecoderFetch",
		"difftest/encoding/json/jsontext/decoder-fetch/testdata/fetch_test.go")
}
