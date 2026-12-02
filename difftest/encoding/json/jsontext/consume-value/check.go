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
	for _, lit := range []string{"null", "true", "false"} {
		add := func(data string, matched, outcome int) {
			for split := 1; split <= len(data); split++ {
				for fail := range 2 {
					code := outcome
					if code == 2 && fail == 1 {
						code = 3
					}
					rows = append(rows, fixture{data, split, matched, code, fail != 0})
					fmt.Fprint(&wire, split, " ", fail)
					for _, b := range []byte(data) {
						fmt.Fprint(&wire, " ", b)
					}
					fmt.Fprintln(&wire)
				}
			}
		}
		for i := 1; i < len(lit); i++ {
			add(lit[:i], i, 2)
		}
		add(lit, len(lit), 0)
		add(lit+"x", len(lit), 0)
		for i := 1; i < len(lit); i++ {
			for b := range 256 {
				if byte(b) == lit[i] {
					continue
				}
				add(lit[:i]+string([]byte{byte(b)})+lit[i+1:], i, 1)
			}
		}
	}
	for _, test := range []struct {
		raw        string
		n, outcome int
	}{
		{`"abc" tail`, 5, 0}, {`""`, 2, 0},
		{"[ ]", 3, 0}, {"[true,null] trailing", 11, 0},
		{"[null true]", 6, 1}, {"[null,", 6, 2},
		{"]", 0, 1}, {"x", 0, 1},
	} {
		rows = append(rows, fixture{test.raw, len(test.raw), test.n, test.outcome, false})
		fmt.Fprint(&wire, len(test.raw), " 0")
		for _, b := range []byte(test.raw) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	for i, got := range check.LeanRows("godiff-jsontext-consume-value", len(rows), &wire) {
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
	if err := os.Setenv("GOLEAN_CONSUME_VALUE", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanConsumeValue", "difftest/encoding/json/jsontext/consume-value/testdata/value_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
