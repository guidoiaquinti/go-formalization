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
	Literal, Data           string
	Split, Matched, Outcome int
	Fail                    bool
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for id, lit := range []string{"null", "true", "false"} {
		add := func(data string, matched, outcome int) {
			for split := 0; split <= len(data); split++ {
				for fail := range 2 {
					code := outcome
					if code == 2 && fail == 1 {
						code = 3
					}
					rows = append(rows, fixture{lit, data, split, matched, code, fail != 0})
					fmt.Fprint(&wire, id, " ", split, " ", fail)
					for _, b := range []byte(data) {
						fmt.Fprint(&wire, " ", b)
					}
					fmt.Fprintln(&wire)
				}
			}
		}
		for i := range len(lit) {
			add(lit[:i], i, 2)
		}
		add(lit, len(lit), 0)
		add(lit+"x", len(lit), 0)
		for i := range len(lit) {
			for b := range 256 {
				if byte(b) == lit[i] {
					continue
				}
				add(lit[:i]+string([]byte{byte(b)})+lit[i+1:], i, 1)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-consume-literal", len(rows), &wire) {
		if r := rows[i]; got != fmt.Sprintf("%d %d", r.Matched, r.Outcome) {
			return fmt.Errorf("fixture %+v: Lean %q", r, got)
		}
	}
	f, err := os.CreateTemp("", "golean-json-literal-*")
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
	if err := os.Setenv("GOLEAN_DECODER_LITERAL", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanDecoderLiteral", "difftest/encoding/json/jsontext/consume-literal/testdata/literal_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
