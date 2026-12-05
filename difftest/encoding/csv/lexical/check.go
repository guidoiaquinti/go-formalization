package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Field []byte
	Comma rune
	Want  string
}

func spec(tc testCase) string {
	valid := utf8.ValidRune(tc.Comma) && !strings.ContainsRune("\x00\"\r\n\ufffd", tc.Comma)
	nl := 0
	if bytes.HasSuffix(tc.Field, []byte{'\n'}) {
		nl = 1
	}
	first, _ := utf8.DecodeRune(tc.Field)
	field := string(tc.Field)
	hasDelimiter := strings.IndexRune(field, tc.Comma) >= 0
	if tc.Comma < utf8.RuneSelf {
		hasDelimiter = bytes.IndexByte(tc.Field, byte(tc.Comma)) >= 0
	}
	quote := field == `\.` || hasDelimiter || strings.ContainsAny(field, "\"\r\n") || unicode.IsSpace(first)
	return fmt.Sprintf("%t|%d|%d|%t", valid, nl, first, quote)
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(field []byte, comma rune) {
		fmt.Fprint(&input, comma)
		for _, b := range field {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		tc := testCase{Field: field, Comma: comma}
		tc.Want = spec(tc)
		cases = append(cases, tc)
	}
	for _, comma := range []rune{-1, 0, '\n', '\r', '"', ',', 127, 128, 'λ', '\ufffd', 0xd800, 0x10ffff, 0x110000} {
		for _, field := range []string{"", `\.`, "\r\n", "λ", "\ufffd", "\xff", "\xc2", "\u2003x", " \t", "a,b"} {
			add([]byte(field), comma)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			field := make([]byte, random.IntN(21))
			for i := range field {
				field[i] = byte(random.Uint32())
			}
			comma := rune(random.IntN(0x110002) - 1)
			switch random.IntN(4) {
			case 0:
				comma = rune(random.IntN(128))
			case 1:
				comma = '\ufffd'
			case 2:
				comma = []rune{'\u2000', 'λ', 0x10ffff}[random.IntN(3)]
				field = append([]byte(string(comma)), field...)
			}
			add(field, comma)
		}
	}
	for i, got := range check.LeanRows("godiff-csv-lexical", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	file, err := os.CreateTemp("", "golean-csv-lexical-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := json.NewEncoder(file).Encode(cases)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_CSV_LEXICAL_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/encoding/csv/lexical/testdata/lexical_test.go"
	if err := check.TestInPackage("encoding/csv", "TestGoLeanCSVLexical", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched CSV lexical helpers on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
