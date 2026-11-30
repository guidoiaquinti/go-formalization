package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Kind, Accepted int
	Failed         bool
	Expected       string
}

func octets(s string) string {
	fields := make([]string, 0, len(s))
	for _, b := range []byte(s) {
		fields = append(fields, strconv.Itoa(int(b)))
	}
	return strings.Join(fields, ",")
}

func main() {
	var fixtures []fixture
	var wire bytes.Buffer
	for kind, literal := range []string{"null", "false", "true"} {
		body := literal + "\n"
		for _, trial := range []struct {
			accepted int
			failed   bool
		}{
			{len(body), false}, {0, true}, {1, true}, {len(literal), true}, {len(body), true},
		} {
			// A pending newline is rendered as an escaped pair for the tuple protocol.
			pending := strings.ReplaceAll(body[trial.accepted:], "\n", "\\n")
			expected := fmt.Sprintf("1 %d %t|%s|%s", trial.accepted, trial.failed,
				pending, octets(body[:trial.accepted]))
			fixtures = append(fixtures, fixture{kind, trial.accepted, trial.failed, expected})
			fail := 0
			if trial.failed {
				fail = 1
			}
			fmt.Fprintln(&wire, kind, trial.accepted, fail)
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-encoder-state-write-token", len(fixtures), &wire) {
		if got != fixtures[i].Expected {
			log.Fatalf("fixture %+v: Lean %q", fixtures[i], got)
		}
	}
	if err := runGo(fixtures); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d encoderState.WriteToken cases passed\n", len(fixtures))
}

func runGo(fixtures []fixture) error {
	f, err := os.CreateTemp("", "golean-encoder-state-write-token-*")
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
	if err := os.Setenv("GOLEAN_ENCODER_STATE_TOKEN", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanEncoderStateToken",
		"difftest/encoding/json/jsontext/encoder-state-write-token/testdata/write_token_test.go")
}
