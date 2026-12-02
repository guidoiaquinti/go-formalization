package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input, Expected string
	Enabled         bool
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	add := func(input, expected string, enabled bool) {
		flag := 0
		if enabled {
			flag = 1
		} else {
			expected = "nil"
		}
		rows = append(rows, fixture{input, expected, enabled})
		fmt.Fprint(&wire, flag)
		for _, b := range []byte(input) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	for _, test := range []struct{ input, expected string }{
		{"A-b_", "set:4,1"}, {"K_ς", "set:7"}, {"kσ", "set:7"},
		{"\xff", "set:8"}, {"�", "set:8"}, {"", "set:9"}, {"_-", "set:9"},
		{"e-mpty", "set:"}, {"n_i_l", "nil"}, {"A B", "nil"},
		{strings.Repeat("a", 40), "set:3"}, {strings.Repeat("A", 39), "nil"},
	} {
		add(test.input, test.expected, true)
		add(test.input, test.expected, false)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20000 {
			var raw strings.Builder
			sample := rng.Intn(5)
			expected := []string{"set:4,1", "set:7", "set:9", "nil", "set:3"}[sample]
			var alphabets []string
			switch sample {
			case 0:
				alphabets = []string{"Aa", "Bb"}
			case 1:
				alphabets = []string{"KkK", "Σσς"}
			case 3:
				alphabets = []string{"Aa", "Bb", " !"}
			case 4:
				for range 40 {
					alphabets = append(alphabets, "Aa")
				}
			}
			for _, group := range alphabets {
				raw.WriteString([]string{"", "-", "_"}[rng.Intn(3)])
				letters := []rune(group)
				raw.WriteRune(letters[rng.Intn(len(letters))])
			}
			raw.WriteString([]string{"", "-", "_"}[rng.Intn(3)])
			add(raw.String(), expected, rng.Intn(5) != 0)
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-lookup-by-folded-name", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-lookup-by-folded-name-*")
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
	if err := os.Setenv("GOLEAN_LOOKUP_BY_FOLDED_NAME", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanLookupByFoldedName", "difftest/encoding/json/v2/lookup-by-folded-name/testdata/lookup_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
