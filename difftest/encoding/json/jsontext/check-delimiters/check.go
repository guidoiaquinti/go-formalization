package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func expectation(phase, delim, next, offset int, success string) string {
	expected := 0
	location := "at start of value"
	switch {
	case phase == 5:
		expected = ':'
		location = "after object name (expecting ':')"
	case (phase == 3 || phase == 6) && next != ']' && next != '}':
		expected = ','
		location = "after array element (expecting ',' or ']')"
		if phase == 6 {
			location = "after object value (expecting ',' or '}')"
		}
	}
	if delim == expected {
		return success
	}
	return fmt.Sprintf("%d %s", offset, location)
}

func main() {
	var wire bytes.Buffer
	var want []string
	for phase := range 7 {
		for _, delim := range []int{0, ',', ':'} {
			for next := range 256 {
				ws := next % 5
				fmt.Fprintln(&wire, phase, delim, next, 13, ws)
				want = append(want, expectation(phase, delim, next, 13+ws, "ok")+"|"+expectation(phase, delim, '"', 13+ws, "reader"))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-check-delimiters", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, expected %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanCheckDelimiters", "difftest/encoding/json/jsontext/check-delimiters/testdata/delim_test.go"); err != nil {
		log.Fatal(err)
	}
}
