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
	Input    string
	Accepted int
	Failed   bool
	Expected string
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
	for _, input := range []struct{ raw, formatted string }{
		{" null ", "null"},
		{" [ true, null ] ", "[true,null]"},
		{" true false ", ""},
		{"[null,]", ""},
	} {
		for _, trial := range []struct {
			accepted int
			failed   bool
		}{{len(input.formatted) + 1, false}, {0, true}, {1, true}} {
			status, count, offset, pending, sent := "syntax", 0, 0, "", ""
			if input.formatted != "" {
				body := input.formatted + "\n"
				status, count, offset = "ok", 1, trial.accepted
				sent = body[:trial.accepted]
				if trial.failed {
					status, pending = "io", body[trial.accepted:]
				}
			}
			expected := fmt.Sprintf("%s %d %d %d|%s|%s", status, 2|len(input.raw),
				count, offset, octets(pending), octets(sent))
			fixtures = append(fixtures, fixture{input.raw, trial.accepted, trial.failed, expected})
			fail := 0
			if trial.failed {
				fail = 1
			}
			fmt.Fprint(&wire, trial.accepted, " ", fail)
			for _, b := range []byte(input.raw) {
				fmt.Fprintf(&wire, " %d", b)
			}
			fmt.Fprintln(&wire)
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-encoder-state-write-value", len(fixtures), &wire) {
		if got != fixtures[i].Expected {
			log.Fatalf("fixture %+v: Lean %q", fixtures[i], got)
		}
	}
	if err := runGo(fixtures); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d encoderState.WriteValue cases passed\n", len(fixtures))
}

func runGo(fixtures []fixture) error {
	f, err := os.CreateTemp("", "golean-encoder-state-write-value-*")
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
	if err := os.Setenv("GOLEAN_ENCODER_STATE_VALUE", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanEncoderStateValue",
		"difftest/encoding/json/jsontext/encoder-state-write-value/testdata/write_value_test.go")
}
