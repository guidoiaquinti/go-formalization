package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Flags, Count       int
	Whole, Input, Want string
}

func main() {
	var cases []fixture
	for a := range 256 {
		for b := range 256 {
			cases = append(cases, fixture{
				Flags: (a + b) % 8, Count: (a + b) % 3, Whole: "[whole]", Input: string([]byte{byte(a), byte(b)}),
			})
		}
	}
	prefixes := []string{"", "\x00", "abc", "x", "x7", "x3Ftail", "x{0}", "x{d800}", "x{110000}rem",
		"x{00ffffff}", "x{10FFFF}tail", "x{}", "x{u}", "x{404", "x{abc\xff}", "x0\xff",
		"0", "1", "07", "0777", "3778", "4000", "\\0", "\\x{1f600}tail", "\\_tail", "\\8", "\\",
		"�x", "😁x", "éx", "[:]", "[:word", "[:word:]", "[:[:word:]:]"}
	for _, name := range []string{"alnum", "alpha", "ascii", "blank", "cntrl", "digit", "graph", "lower", "print",
		"punct", "space", "upper", "word", "xdigit", "INVALID", ""} {
		prefixes = append(prefixes, "[:"+name+":]rest", "[:^"+name+":]rest")
	}
	for _, key := range "dDsSwWpnP" {
		prefixes = append(prefixes, "\\"+string(key)+"rest")
	}
	for _, input := range prefixes {
		for flags := range 8 {
			for count := range 3 {
				cases = append(cases, fixture{Flags: flags, Count: count, Whole: "[a-z", Input: input})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			raw := make([]byte, random.Intn(20))
			_, err := random.Read(raw)
			must(err)
			input := string(raw)
			switch i % 4 {
			case 0:
				input = prefixes[random.Intn(len(prefixes))] + input
			case 1:
				input = fmt.Sprintf("x{%x}%s", random.Intn(0x200000), input)
			case 2:
				input = fmt.Sprintf("%o%s", random.Intn(512), input)
			}
			cases = append(cases, fixture{Flags: random.Intn(8), Count: random.Intn(3), Whole: "[" + input, Input: input})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&input, "%d %d %d", c.Flags, c.Count, len(c.Whole))
		raw := c.Whole + c.Input
		for i := range len(raw) {
			fmt.Fprintf(&input, " %d", raw[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-regexp-parser-escapes")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-regexp-parser-escapes", len(cases), &input) {
		c := cases[i]
		c.Want = lean
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_PARSER_ESCAPES", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanParserEscapes",
		"difftest/regexp/syntax/parser-escapes/testdata/parser_escapes_test.go"))
	fmt.Printf("%d parser escape cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
