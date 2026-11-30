package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Enabled     bool
	Input, Want string
}

func bytesWire(in string) string {
	fields := make([]string, len(in))
	for i := range len(in) {
		fields[i] = strconv.Itoa(int(in[i]))
	}
	return strings.Join(fields, ",")
}

func expected(row fixture) string {
	flagCodes := []int{2, 4, 512, 1024, 32, 64, 128, 256, 4096, 8192, 2048}
	var results []string
	for _, code := range flagCodes {
		if row.Enabled {
			code++
		}
		results = append(results, strconv.Itoa(code))
	}
	invalid := strings.TrimLeft(row.Input, " \t")
	if invalid == "" {
		s := bytesWire(row.Input)
		results = append(results, "indent:18432:18432:"+s+":", "prefix:34816:34816::"+s)
	} else {
		runeValue, width := utf8.DecodeRuneInString(invalid)
		quoted := strconv.QuoteRune(runeValue)
		if runeValue == utf8.RuneError && width == 1 {
			quoted = fmt.Sprintf("'\\x%02x'", invalid[0])
		}
		message := "json: invalid character " + quoted + " in indent"
		results = append(results, "panic:"+bytesWire(message), "panic:"+bytesWire(message+" prefix"))
	}
	return strings.Join(results, "|")
}

func main() {
	var cases []fixture
	for _, enabled := range []bool{false, true} {
		for _, s := range []string{"", " ", "  ", "   ", "    ", "     ", "\t", " \t \t", " \u00a0 ", "\t界\t", "\t'", "\t\"", "  \U0001f4a9", "\t\ufeff", "\t\ufffd", "\t\xff", " \x00\t"} {
			cases = append(cases, fixture{Enabled: enabled, Input: s})
		}
	}
	for a := range 256 {
		for b := range 256 {
			cases = append(cases, fixture{Enabled: (a+b)%2 == 0, Input: string([]byte{byte(a), byte(b)})})
		}
	}
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			input := make([]byte, random.Intn(30))
			if i%3 == 0 {
				for j := range input {
					input[j] = " \t"[random.Intn(2)]
				}
			} else {
				_, err := random.Read(input)
				must(err)
				input = append([]byte(" \t\t "), input...)
			}
			cases = append(cases, fixture{Enabled: i%2 == 0, Input: string(input)})
		}
	}
	var input bytes.Buffer
	for _, r := range cases {
		if r.Enabled {
			input.WriteByte('1')
		} else {
			input.WriteByte('0')
		}
		for i := range len(r.Input) {
			fmt.Fprint(&input, " ", r.Input[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-json-text-options")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-jsontext-option-constructors", len(cases), &input) {
		row := cases[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(encoder.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_JSON_TEXT_OPTIONS", file.Name()))
	must(check.TestInPackage("encoding/json/jsontext", "TestGoLeanTextOptions",
		"difftest/encoding/json/jsontext/option-constructors/testdata/text_options_test.go"))
	fmt.Printf("%d JSON text option cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
