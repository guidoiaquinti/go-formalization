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
	Data                    string
	Split, Matched, Outcome int
	Fail                    bool
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	add := func(data string, matched, outcome int) {
		for split := 0; split <= len(data); split++ {
			for fail := range 2 {
				n, code := matched, outcome
				if fail == 1 && (code == 2 || code == 0 && n == len(data)) {
					n, code = 0, 3
				}
				rows = append(rows, fixture{data, split, n, code, fail != 0})
				fmt.Fprint(&wire, split, " ", fail)
				for _, b := range []byte(data) {
					fmt.Fprint(&wire, " ", b)
				}
				fmt.Fprintln(&wire)
			}
		}
	}
	for _, integer := range []string{"0", "1", "13", "-0", "-4", "-20"} {
		for _, frac := range []string{"", ".0", ".25"} {
			for _, exponent := range []string{"", "e0", "E-8", "e+19"} {
				value := integer + frac + exponent
				for _, end := range []string{"", ",", "]", "x", "\xff"} {
					add(value+end, len(value), 0)
				}
			}
		}
	}
	for _, value := range []string{"", "-", "1.", "-42.", "1e", "1E+", "0.1E-"} {
		add(value, 0, 2)
	}
	for _, value := range []string{"+1", ".", "x", " 1", "\xff"} {
		add(value, 0, 1)
	}
	add("-x", 1, 1)
	add("1.x", 2, 1)
	add("1e+x", 3, 1)
	add("00", 1, 0)
	add("-01", 2, 0)
	add("1e2e3", 3, 0)
	for i, got := range check.LeanRows("godiff-jsontext-consume-number", len(rows), &wire) {
		if r := rows[i]; got != fmt.Sprintf("%d %d", r.Matched, r.Outcome) {
			return fmt.Errorf("fixture %+v: Lean %q", r, got)
		}
	}
	f, err := os.CreateTemp("", "golean-json-number-*")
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
	if err := os.Setenv("GOLEAN_DECODER_NUMBER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanDecoderNumber", "difftest/encoding/json/jsontext/consume-number/testdata/number_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
